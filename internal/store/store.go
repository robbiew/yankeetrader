package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/robbiew/yankeetrader/internal/game"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// DurabilityError means world.json was replaced successfully, but synchronizing
// its directory failed. The visible update is committed; callers must not treat
// this error as a rollback or automatically repeat a resource-spending action.
type DurabilityError struct{ Err error }

func (e *DurabilityError) Error() string {
	return fmt.Sprintf("Update committed, but storage durability could not be confirmed: %v", e.Err)
}
func (e *DurabilityError) Unwrap() error { return e.Err }

type Store struct {
	Dir  string
	ship *shipSession
	// syncDirectory permits deterministic durability-failure tests; nil uses the OS.
	syncDirectory func(string) error
}
type shipSession struct {
	plasmaActive     *game.PlasmaIntent
	missileActive    string
	missileDigest    [32]byte
	arrivalMu        sync.Mutex
	disruption       *game.Disruption
	arrivalRNG       func() float64
	arrivalNow       func() time.Time
	arrivalDeadline  time.Time
	arrivalReceipt   game.ArrivalOutcome
	planetActive     string
	planetDigest     [32]byte
	lotteryActive    *game.LotteryIntent
	encounterMu      sync.Mutex
	mercenaryHostile bool
	warpActive       string
	antiActive       string
	antiVisibility   *game.Visibility
	bribeActive      string
	spyMu            sync.Mutex
	id               int
	generation       uint64
	season           uint64
	genesisActive    *game.GenesisIntent
	spies            *game.SpyNetwork
	visibility       *game.Visibility
	spyRNG           func() float64
}

// ForShip binds this copy to the epoch and incarnation captured during login.
// Never infer the epoch from a later View: a reset may reuse the same player ID.
// Administrative maintenance and fresh login use the unbound store.
func (s Store) ForShip(id int, generation, season uint64) Store {
	s.ship = &shipSession{id: id, generation: generation, season: season, spies: game.NewSpyNetwork(id, generation, season)}
	return s
}
func (s Store) checkShip(w *game.World) error {
	if s.ship != nil {
		return w.CheckSession(s.ship.id, s.ship.generation, s.ship.season)
	}
	return nil
}

func (s Store) locked(fn func() error) error {
	if err := os.MkdirAll(s.Dir, 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(s.Dir, "world.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = lock(f); err != nil {
		return err
	}
	defer unlock(f)
	return fn()
}
func (s Store) load() (*game.World, error) {
	f, e := os.Open(filepath.Join(s.Dir, "world.json"))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	var w game.World
	d := json.NewDecoder(io.LimitReader(f, 32<<20))
	d.DisallowUnknownFields()
	if e = d.Decode(&w); e != nil {
		return nil, fmt.Errorf("read world: %w", e)
	}
	var extra any
	if e = d.Decode(&extra); e != io.EOF {
		return nil, errors.New("trailing or oversized world data")
	}
	if e = w.Upgrade(); e != nil {
		return nil, e
	}
	if e = w.Validate(); e != nil {
		return nil, fmt.Errorf("invalid saved world: %w", e)
	}
	return &w, nil
}

// removeAbandoned deletes staged saves left by a door that was killed before it
// replaced the world. The caller holds the store lock, so none is in use. A
// leftover that cannot be deleted never blocks a save.
func (s Store) removeAbandoned() {
	names, _ := filepath.Glob(filepath.Join(s.Dir, ".world-*"))
	for _, name := range names {
		_ = os.Remove(name)
	}
}
func (s Store) save(w *game.World) error {
	if e := w.Validate(); e != nil {
		return e
	}
	b, e := json.MarshalIndent(w, "", "  ")
	if e != nil {
		return e
	}
	s.removeAbandoned()
	f, e := os.CreateTemp(s.Dir, ".world-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	defer f.Close()
	if _, e = f.Write(append(b, '\n')); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = replaceWorld(name, filepath.Join(s.Dir, "world.json")); e != nil {
		return e
	}
	syncDirectory := s.syncDirectory
	if syncDirectory == nil {
		syncDirectory = syncDir
	}
	if e = syncDirectory(s.Dir); e != nil {
		return &DurabilityError{Err: e}
	}
	return nil
}
func (s Store) Create(w *game.World) error {
	return s.locked(func() error {
		_, e := os.Stat(filepath.Join(s.Dir, "world.json"))
		if e == nil {
			return errors.New("world already exists; initialization will not overwrite it")
		}
		if !os.IsNotExist(e) {
			return e
		}
		return s.save(w)
	})
}
func (s Store) Update(fn func(*game.World) error) error { return s.update(fn, false, false) }
func (s Store) update(fn func(*game.World) error, allowMines, allowDefense bool) error {
	return s.updateState(fn, allowMines, allowDefense, nil)
}
func (s Store) updateState(fn func(*game.World) error, allowMines, allowDefense bool, spyFn func(*game.World, *game.SpyNetwork) error) error {
	return s.updateStatePhase(fn, allowMines, allowDefense, spyFn, nil)
}

// A preflight selects pre-action spy staging for confirmed launches. Its staged
// grants remain private until save and cannot expand the sealed weapon snapshot.
func (s Store) updateStatePhase(fn func(*game.World) error, allowMines, allowDefense bool, spyFn func(*game.World, *game.SpyNetwork) error, preflight func(*game.World) error) error {
	if s.ship != nil {
		s.ship.arrivalMu.Lock()
		defer s.ship.arrivalMu.Unlock()
	}
	if spyFn != nil && s.ship != nil {
		s.ship.spyMu.Lock()
		defer s.ship.spyMu.Unlock()
	}
	return s.locked(func() error {
		w, e := s.load()
		if e != nil {
			return e
		}
		if e = s.checkShip(w); e != nil {
			return e
		}
		var originSector int
		var originSequence uint64
		if s.ship != nil && s.ship.disruption != nil {
			if !time.Now().Before(s.ship.arrivalDeadline) {
				return errors.New("session time expired")
			}
			if e = w.BindDisruption(*s.ship.disruption, s.ship.arrivalRNG, s.ship.arrivalNow); e != nil {
				return e
			}
			originSector = w.Players[s.ship.id].Sector
			originSequence = w.Players[s.ship.id].WarpSequence
			if w.Disrupted(s.ship.id, originSector) && !(allowMines && allowDefense) {
				return errors.New("resolve the current disruption before acting")
			}
		}
		if s.ship != nil && !allowMines && w.HasMineEncounter(s.ship.id) {
			return game.ErrMineEncounter
		}
		if s.ship != nil && !allowDefense && w.HostileDefense(s.ship.id, w.Players[s.ship.id].Sector) {
			return game.ErrDefenseEncounter
		}
		var staged *game.SpyNetwork
		stage := func() error {
			if spyFn == nil {
				return nil
			}
			if s.ship == nil {
				return errors.New("spies require a bound ship session")
			}
			staged = s.ship.spies.Clone()
			if s.ship.visibility != nil && w.CheckSession(s.ship.id, s.ship.generation, s.ship.season) == nil {
				if e := staged.ObserveVisibility(w, s.ship.visibility); e != nil {
					return e
				}
			}
			return spyFn(w, staged)
		}
		if preflight != nil {
			if e = preflight(w); e != nil {
				return e
			}
			if e = stage(); e != nil {
				return e
			}
		}
		if e = fn(w); e != nil {
			return e
		}
		if s.ship != nil && s.ship.disruption != nil {
			p := w.Players[s.ship.id]
			if w.Season != s.ship.season {
				return game.ErrSeasonChanged
			}
			if p == nil || (p.ShipGeneration != s.ship.generation && !(p.Death != nil && p.ShipGeneration-1 == s.ship.generation)) {
				return game.ErrShipChanged
			}
			if p.Sector != originSector || p.WarpSequence != originSequence {
				if e = w.FinishArrival(); e != nil {
					return e
				}
			}
			if !time.Now().Before(s.ship.arrivalDeadline) {
				return errors.New("session time expired")
			}
		}
		if preflight == nil {
			if e = stage(); e != nil {
				return e
			}
		}

		e = s.save(w)
		var durability *DurabilityError
		if e != nil && !errors.As(e, &durability) {
			return e
		}
		if staged != nil {
			*s.ship.spies = *staged
			staged.PublishVisibility(s.ship.visibility)
		}
		if s.ship != nil && s.ship.disruption != nil {
			out := w.ArrivalOutcome()
			if len(out.Warps) > 0 {
				s.ship.arrivalReceipt = out
			}
		}
		return e
	})
}
func (s Store) View() (*game.World, error) {
	if s.ship != nil {
		s.ship.arrivalMu.Lock()
		defer s.ship.arrivalMu.Unlock()
	}
	var w *game.World
	err := s.locked(func() error { var e error; w, e = s.load(); return e })
	if err == nil {
		err = s.checkShip(w)
	}
	if err != nil {
		return nil, err
	}
	if s.ship != nil && s.ship.disruption != nil {
		err = w.BindDisruption(*s.ship.disruption, nil, nil)
	}
	return w, err
}

// AcknowledgeRadio only changes this bound recipient's read flag. This metadata
// update remains available during an encounter without opening a mutation bypass.
func (s Store) AcknowledgeRadio(messageID uint64) error {
	if s.ship == nil {
		return errors.New("radio acknowledgement requires a bound ship session")
	}
	return s.update(func(w *game.World) error { return w.AcknowledgeRadio(s.ship.id, messageID) }, true, true)
}

// RefreshScoresOnLogout publishes only score metadata from the current world.
// It cannot mutate encounter resources, and always checks the bound generation.
func (s Store) RefreshScoresOnLogout(deadline time.Time) error {
	if s.ship == nil {
		return errors.New("score publication requires a bound ship session")
	}
	return s.update(func(w *game.World) error {
		if !time.Now().Before(deadline) {
			return errors.New("session time expired")
		}
		if _, err := w.RefreshRankings(s.ship.id); err != nil {
			return err
		}
		if !time.Now().Before(deadline) {
			return errors.New("session time expired")
		}
		return nil
	}, true, true)
}

// ResolveMines is the bound-session entry point for resolving a minefield.
// Death is saved successfully before the caller observes its invalid generation.
func (s Store) ResolveMines(now time.Time, rng func() float64) (game.MineOutcome, error) {
	if s.ship == nil {
		return game.MineOutcome{}, errors.New("mine resolution requires a bound ship session")
	}
	var result game.MineOutcome
	err := s.update(func(w *game.World) error {
		var err error
		result, err = w.ResolveMinefield(s.ship.id, rng, now)
		return err
	}, true, true)
	return result, err
}

// DefenseEncounter is the bound entry point permitted to fight or flee a current
// hostile group. Ordinary account mutations remain blocked there.
func (s Store) DefenseEncounter(entry game.DefenseIntent, rng func() float64, now, deadline time.Time) (game.DefenseOutcome, error) {
	if s.ship == nil || entry.Player != s.ship.id {
		return game.DefenseOutcome{}, errors.New("defense encounter requires the bound player")
	}
	s.ship.encounterMu.Lock()
	defer s.ship.encounterMu.Unlock()
	s.ship.bribeActive = ""
	var out game.DefenseOutcome
	err := s.update(func(w *game.World) error {
		if !time.Now().Before(deadline) {
			return errors.New("session time expired")
		}
		var err error
		out, err = w.CommitDefense(entry, rng, now)
		if err == nil && !time.Now().Before(deadline) {
			return errors.New("session time expired")
		}
		return err
	}, false, true)
	var durability *DurabilityError
	if (err == nil || errors.As(err, &durability)) && entry.Defense.Owner == game.MercenaryOwner && out.Battle.DefenderLosses > 0 {
		s.ship.mercenaryHostile = true
	}
	return out, err
}

// AcknowledgeBattleReport is limited to the bound living recipient's read flag,
// including while hostile fighters block ordinary resource mutations.
func (s Store) AcknowledgeBattleReport(reportID uint64) error {
	if s.ship == nil {
		return errors.New("battle report acknowledgement requires a ship session")
	}
	return s.update(func(w *game.World) error { return w.AcknowledgeBattleReport(s.ship.id, reportID) }, true, true)
}
