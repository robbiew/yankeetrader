// Append to observe_port_transfer.js on the pinned arm64 host. Count
// normal-core dispatch addresses only inside selected DOS intervals.
// A dispatch is not a charge for each repeated string iteration.
if (CONFIG.observe) {
 const rows = {};
 let hook = null, row = null, irq = 0;
 const writes = new Set([1,2,3,4,7,8,15,16,31,32,63,64,127,128,255,256,511,512,998,999]);
 const dates = new Set([233,235,467,701,930]);
 const timers = new Set([227,232,461,467,469,701,703,935,937]);
 const reads = new Set([232,466,695]);
 function startup(i) {
  if (i<25 || i>=884) return false;
  if (i<122) return true;
  return !((i>=132 && i<=260) || (i>=262 && i<=318) ||
   (i>=372 && i<=503) || (i>=511 && i<=642) ||
   (i>=671 && i<=747) || (i>=755 && i<=880));
 }
 Interceptor.attach(address(0x9f1a0), {
  onEnter(args) {
   if (!row || irq) return;
   this.entry = [row[0].length,args[0].toUInt32(),registers.add(4).readU16(),cycles.readS32()];
   row[1].push(this.entry);
  },
  onLeave() {
   if (this.entry) this.entry.push(cycles.readS32(),registers.add(4).readU16());
  }
 });
 Interceptor.attach(address(0xdb690), {onEnter() {
  const i = events.length-1;
  const port = 1+Math.floor((i-884)/6), phase = (i-884)%6;
  row = null;
  if (startup(i) || (phase===1 && timers.has(port)) || (phase===0 && dates.has(port)) ||
      (phase===3 && writes.has(port)) || (phase===5 && reads.has(port))) {
   row = rows[i] = [[],[],[]];
  }
  if (row && !hook) hook = Interceptor.attach(address(0x84e14), function() {
   if (!row || irq) return;
   row[0].push(this.context.x1.toUInt32());
   const i = events.length-1;
   if (i===97 || i===102 || i===120 || i===121)
    row[2].push([cycles.readS32(),left.readS32(),pic.readU32()]);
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
