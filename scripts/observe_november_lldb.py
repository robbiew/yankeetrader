"""LLDB Python entry point for the pinned arm64 DOSBox Staging 0.83.1."""
import json
import os
from pathlib import Path


def record(debugger):
    import lldb

    directory = Path(os.environ['YT_TRACE_DIR'])
    argv = json.loads((directory / 'launch.json').read_bytes())
    target = debugger.GetSelectedTarget()
    debugger.SetAsync(False)
    # DOS_21Handler jump table at 1003e8ab8. Read before the branch
    # overwrites AX for INT 1A. Include the shell's DATE and TIME setters.
    base = 0x100000000
    offsets = {42: 0xdca70, 43: 0xdbe10, 44: 0xdc1e4, 45: 0xdc6e8}
    for offset in offsets.values():
        bp = target.BreakpointCreateBySBAddress(target.ResolveFileAddress(base + offset))
        if bp.GetNumLocations() != 1:
            raise RuntimeError('missing DOS clock breakpoint')
    process = target.LaunchSimple(argv[1:], ['SDL_VIDEODRIVER=dummy', 'SDL_AUDIODRIVER=dummy'], str(directory))

    def read(address, width=4):
        err = lldb.SBError()
        value = process.ReadUnsignedFromMemory(address, width, err)
        if err.Fail():
            raise RuntimeError(str(err))
        return value

    def signed(address):
        return (read(address) + 2**31) % 2**32 - 2**31

    events = []
    try:
        origin = target.ResolveFileAddress(base).GetLoadAddress(target)
        while process.GetState() == lldb.eStateStopped:
            thread = next(t for t in process if t.GetStopReason() == lldb.eStopReasonBreakpoint)
            ah = read(origin + 0x462721, 1)
            if thread.GetFrameAtIndex(0).GetPC() != origin + offsets[ah]:
                raise RuntimeError('unexpected DOS function')
            # PIC_Ticks, CPU_Cycles, CPU_CycleLeft, CPU_CycleMax and BDA ticks.
            events.append([ah, read(origin + 0x1477e88), signed(origin + 0x462868),
                           signed(origin + 0x4349f0), read(origin + 0x4349f4),
                           read(read(origin + 0x1477e80, 8) + 0x46c)])
            if len(events) > 3000 or process.Continue().Fail():
                raise RuntimeError('clock observation failed')
        if process.GetState() != lldb.eStateExited or process.GetExitStatus() != 0:
            raise RuntimeError('DOSBox did not exit cleanly')
        (directory / 'events.json').write_text(json.dumps(events))
    finally:
        if process.GetState() != lldb.eStateExited:
            process.Kill()
