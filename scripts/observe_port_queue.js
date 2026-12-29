// Appended to the frozen transfer observer on its pinned arm64 host.
// Follow every scan transfer through the first successful PIC_RunQueue.
// PIC_RunQueue loads the queue head at image offset 0x2009308.
// Preserve exact little-endian binary64 times, including overdue entries.
function deadline() {
 const head = address(0x2009308).readPointer();
 return head.isNull() ? null : hex(head, 8);
}
let pending;
const snapshot = () => [pic.readU32(), cycles.readS32(), left.readS32()];
if (CONFIG.observe) {
 Interceptor.attach(address(0xdb690), {
  onEnter() {
   if (pending) errors.push('guest reentered DOS before resume');
   this.index = events.length;
  },
  onLeave() {
   const row = events[this.index-1];
   if (this.index >= 888 && this.index <= 6878 && row && row.length === 10)
    pending = row;
  }
 });
 Interceptor.attach(address(0x26b4e0), {
  onEnter() { if (pending) {
   pending.push(...snapshot());
   this.before = deadline();
  } },
  onLeave(ret) {
   if (!pending) return;
   const ok = ret.toInt32() & 1;
   pending.push(ok, ...snapshot());
   if (ok) {
    pending.push(this.before, deadline());
    pending = null;
   }
  }
 });
 Interceptor.attach(address(0x26b6bc), {
  onEnter() { if (pending) pending.push(...snapshot()); },
  onLeave() { if (pending) pending.push(...snapshot()); }
 });
}
