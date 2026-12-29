// Append to observe_port_transfer.js. Record work, never absolute time.
// Rows are indexed by the preceding DOS call, starting at TIMER 122.
if (CONFIG.observe) {
 const work = Array.from({length:6878}, () => [0,0,0,0]);
 const current = () => events.length >= 123 && events.length <= 6877
                     ? work[events.length-1] : null;
 const balance = () => Math.max(0, cycles.readS32()+left.readS32());
 let depth = 0;
 Interceptor.attach(address(0x84da4), { // CPU_Core_Normal_Run
  onEnter() {
   if (depth++ !== 0) return;
   this.row = current();
   if (this.row) this.start = balance();
  },
  onLeave() {
   depth--;
   if (this.row) this.row[2] += this.start-balance();
  }
 });
 for (const offset of [0x26c184,0x26c728]) { // byte I/O outside the core
  Interceptor.attach(address(offset), {
   onEnter() {
    if (depth) return;
    this.row = current();
    if (this.row) this.start = balance();
   },
   onLeave() {
    if (this.row) this.row[3] += this.start-balance();
   }
  });
 }
 Interceptor.attach(address(0xdb690), {
  onEnter() {
   const row = current();
   if (row) {
    row[0] = events[events.length-1][0];
    if (row[0] === 63 || row[0] === 64) row[1] = registers.add(4).readU16();
   }
   if (events.length === 6879) events[0].push(work.slice(122,6877));
  }
 });
}
