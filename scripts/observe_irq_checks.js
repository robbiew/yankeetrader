// Append to observe_port_transfer.js. Independently count failed
// decrements before IRQ0 for the three ambiguous TIMER intervals.
if (CONFIG.observe) {
 let checks = 0, depth = 0, active = false;
 Interceptor.attach(address(0xdb690), {
  onEnter() {
   checks = 0;
   active = [3519,4437,4569].includes(events.length-1);
  }
 });
 Interceptor.attach(address(0x84da4), {
  onEnter() { depth++; },
  onLeave() {
   if (--depth === 0 && active && cycles.readS32() < 0) checks++;
  }
 });
 Interceptor.attach(address(0xc6a90), {
  onEnter(args) {
   if (active && args[0].toUInt32() === 8)
    events[events.length-1].push(checks,pic.readU32(),cycles.readS32(),left.readS32());
  }
 });
}
