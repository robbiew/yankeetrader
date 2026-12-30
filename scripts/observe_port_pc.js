// Append to observe_port_transfer.js on the pinned arm64 host. Count
// normal-core dispatch addresses only inside selected DOS intervals.
// A dispatch is not a charge for each repeated string iteration.
if (CONFIG.observe) {
 const rows = {};
 let hook = null, row = null, irq = 0;
 const setup = new Set([377,378,503,755,756,758,760,762,848,850]);
 const writes = new Set([2,3,4,7,8,31,32,63,64,127,128,255,256,511,512,999]);
 const dates = new Set([232,233,235,467,701,930]);
 const timers = new Set([227,232,461,467,469,701,703,935,937]);
 const reads = new Set([231,232,466,695]);
 Interceptor.attach(address(0xdb690), {onEnter() {
  const i = events.length-1;
  const port = 1+Math.floor((i-884)/6), phase = (i-884)%6;
  row = null;
  if (setup.has(i) || (phase===1 && timers.has(port)) || (phase===0 && dates.has(port)) ||
      (phase===3 && writes.has(port)) || (phase===5 && reads.has(port))) {
   row = rows[i] = [];
  }
  if (row && !hook) hook = Interceptor.attach(address(0x84e14), function() {
   if (row && !irq) row.push(this.context.x1.toUInt32());
  });
  if (!row && hook) {
   hook.detach();
   hook = null;
  }
  if (i===6879 && events[0].length===5) events[0].push(rows);
 }});
 Interceptor.attach(address(0xc6a90), {onEnter(args) {
  if (args[0].toUInt32()===8 || irq) irq++;
 }});
 Interceptor.attach(address(0xc7838), {onEnter() {if (irq) irq--;}});
}
