// Append to observe_port_transfer.js. Isolate the interval from
// function 4c at call 8 to function 2b at call 9.
const state=()=>[pic.readU32(),cycles.readS32(),left.readS32()];
if (CONFIG.observe) {
 for (const [kind,offset] of [[1,0x26c184],[2,0x26c728],[3,0x26b4e0],[4,0x26b6bc]]) {
  Interceptor.attach(address(offset), {
   onEnter(args) {
    if (events.length!==9) return;
    this.sample=[kind,kind<=2 ? args[0].toUInt32() & 0xffff : 0,...state()];
    events[8].push(this.sample);
   },
   onLeave() { if (this.sample) this.sample.push(...state()); }
  });
 }
}
