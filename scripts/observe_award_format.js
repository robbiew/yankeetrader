// Append to observe_pursuit_work.js for the zero-copy award. Count
// decoder visits only, retaining no instruction bytes or register dumps.
if (CONFIG.observe) {
 const selected = new Set([7105,7397,7777,8180,8559,8933,9282,
                           33016,33053,35560,35593,37108,37145]);
 let listener = null;
 Interceptor.attach(address(0xdb690), {onEnter() {
  if (listener) { listener.detach(); listener = null; }
  const index = events.length - 16618;
  if (!current() || !selected.has(index)) return;
  const counts = [0,0,0,0,0];
  current().push(counts);
  let combatFormat = false;
  listener = Interceptor.attach(address(0x84e14), function() {
   const pc = this.context.x1.toUInt32();
   if (index < 10000) {
    if (pc < 65536) combatFormat = pc === 0x74c3;
    if (!combatFormat) return;
   }
   switch (pc) {
    case 0x9acfa: counts[0]++; break; // DOUBLE shift
    case 0x9ad28: counts[1]++; break; // repeated subtraction
    case 0x9b456: counts[2]++; break; // digits
    case 0x9ac9b: counts[3]++; break; // SINGLE shift
    case 0x9ad5e: counts[4]++; break; // high decimal group
   }
  });
 }});
}
