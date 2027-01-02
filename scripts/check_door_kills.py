"""Kill real Door32 processes while they play, then audit the shared world.

Each caller moves between two sectors, so every acknowledged command has a
known turn count. Killed doors are never allowed to clean up. This covers
process termination, not power loss. Meanwhile a reader keeps opening the save
without the store lock, as a backup or virus scanner does. The disposable world
is under --out.
"""
import argparse
import json
from pathlib import Path
import random
import re
import threading
import time

from simulate_bbs_campaign import ROOT, WINDOWS, Caller, Campaign

PROMPT=re.compile(r'Sector (\d+) \| \d+ credits \| (\d+) turns > ')


def neighbours(world):
    # A pair that warps both ways, starting where every ship is built.
    for to in world['Sectors']['1']['Warps']:
        if to!=1 and 1 in world['Sectors'][str(to)]['Warps']:return 1,to
    raise AssertionError('no two-way warp from sector 1')


class Worker:
    def __init__(self,campaign,uid,pair):
        self.campaign=campaign;self.uid=uid;self.pair=pair;self.error=None
        self.kills=self.moves=0;self.alias=f'Pilot{uid}'
    def run(self,deadline,seed):
        try:self.play(deadline,random.Random(seed))
        except BaseException as error:self.error=error
    def play(self,deadline,rng):
        while time.monotonic()<deadline:
            caller=Caller(self.campaign,self.uid,self.alias)
            sector,turns=map(int,PROMPT.search(caller.clean.decode('ascii','replace')).groups())
            if turns<20:caller.finish();return
            timer=threading.Timer(rng.uniform(.05,1.2),caller.proc.kill);timer.start()
            sent=False
            try:
                while True:
                    target=self.pair[1] if sector==self.pair[0] else self.pair[0]
                    sent=True;caller.send(f'm {target}')
                    out=caller.expect(rb'Sector \d+ \| \d+ credits \| \d+ turns > ')
                    assert 'replace world' not in out,out
                    sector,turns=map(int,PROMPT.findall(out)[-1]);sent=False;self.moves+=1
                    if sector not in self.pair:break  # a black hole moved the ship
            except (AssertionError,OSError):
                if caller.proc.wait(timeout=5)==0:raise
            finally:
                timer.cancel()
                if caller.proc.poll() is None:caller.proc.kill()
                caller.proc.wait(timeout=5);caller.client.close();caller.closed=True;caller.save()
            self.kills+=1
            saved=self.campaign.player(caller)
            # An acknowledged move is on disk. The unacknowledged one may be too.
            assert saved['Turns']<=turns,('acknowledged move was lost',self.alias,turns,saved)
            if saved['Turns']==turns:assert saved['Sector']==sector,(sector,saved)
            else:assert sent,('turns changed without a command',turns,saved)
            if saved['Sector'] not in self.pair:return  # stranded: stop, still audited


class Scanner:
    """Hold the save open for a moment, over and over."""
    def __init__(self,path):
        self.path=path;self.opens=0;self.stopping=threading.Event()
        self.thread=threading.Thread(target=self.run,daemon=True)
    def run(self):
        while not self.stopping.wait(.15):
            try:
                with self.path.open('rb') as save:
                    save.read();self.stopping.wait(.1);self.opens+=1
            except OSError:pass  # a save was replacing it
    def stop(self):self.stopping.set();self.thread.join()


def main():
    parser=argparse.ArgumentParser()
    parser.add_argument('--out',type=Path,required=True)
    parser.add_argument('--seed',type=int,default=36)
    parser.add_argument('--callers',type=int,default=6)
    parser.add_argument('--seconds',type=float,default=40)
    parser.add_argument('--sectors',type=int,default=32)
    args=parser.parse_args()
    campaign=Campaign(args.out,ROOT/('bin/yt.exe' if WINDOWS else 'bin/yt'),args.seed,20,args.sectors)
    pair=neighbours(campaign.world());deadline=time.monotonic()+args.seconds
    workers=[Worker(campaign,uid,pair) for uid in range(1,args.callers+1)]
    threads=[threading.Thread(target=w.run,args=(deadline,args.seed*100+w.uid)) for w in workers]
    scanner=Scanner(campaign.data/'world.json');scanner.thread.start()
    for thread in threads:thread.start()
    for thread in threads:thread.join()
    scanner.stop()
    errors=[repr(w.error) for w in workers if w.error]
    # The lock must be free again: one more caller logs in and quits normally.
    # That login saves, which clears whatever the killed doors left behind.
    last=Caller(campaign,args.callers+1,'Survivor');last.finish()
    world=campaign.world()
    leftovers=sorted(p.name for p in campaign.data.iterdir() if p.name.startswith('.world-'))
    if leftovers:errors.append('staged saves were left behind')
    if not all((sum(w.kills for w in workers),sum(w.moves for w in workers),scanner.opens)):errors.append('nothing was exercised')
    if last.forced_stop or last.proc.returncode:errors.append('final caller did not exit normally')
    summary={'errors':errors,'kills':sum(w.kills for w in workers),'moves':sum(w.moves for w in workers),
             'scans':scanner.opens,'snapshots':campaign.snapshots_checked,'players':len(world['Players']),'leftover_temp_files':leftovers}
    (args.out/'kills.json').write_text(json.dumps(summary,indent=2)+'\n')
    print(json.dumps(summary));raise SystemExit(bool(errors))


if __name__=='__main__':main()
