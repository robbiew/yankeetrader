// Append to observe_pursuit_work.js. Observe outer decoder exits and
// IRQ0 nesting. On a separate pass sample foreground dispatch addresses
// and string iterations between selected candidate TIME calls.
if (CONFIG.observe) {
 let irq = 0, hook = null, sample = null;
 Interceptor.attach(address(0x84da4), {
  onEnter() {
   const row = current();
   if (!row || !helpers || depth !== 1) return;
   if (!row.grants) {
    row.grants = [];
    row.push(row.grants);
   }
   this.grant = [cycles.readS32(), left.readS32(), irq];
   row.grants.push(this.grant);
  },
  onLeave() {
   if (this.grant) this.grant.push(cycles.readS32(), left.readS32());
  }
 });
 Interceptor.attach(address(0xc6a90), {onEnter(args) {
  const v = args[0].toUInt32();
  if (v === 8 || irq) {
   irq++;
   if (current() && helpers) current().push(['irq', v, cycles.readS32(), left.readS32()]);
  }
 }});
 Interceptor.attach(address(0xc7838), {onEnter() { if (irq) irq--; }});
 const selected = new Set(terminal ? [4,6,43,95,201,227,253,305] :
                          [19,20,21,22,25,42,45,94,97,104,140,318]);
 let last = 0;
 if (observeDispatch) {
  Interceptor.attach(address(0xdb690), {onEnter() {
   sample = null;
   if (selected.has(helpers) && (!terminal || (current()[0] === 63 &&
       current()[8] === 37652 && last !== helpers))) {
    last = helpers;
    sample = {pc: [], ops: []};
    current().push(sample);
    if (!hook) hook = Interceptor.attach(address(0x84e14), function() {
     if (sample && !irq) sample.pc.push(this.context.x1.toUInt32());
    });
   } else if (hook) {
    hook.detach();
    hook = null;
   }
  }});
  Interceptor.attach(address(0x9f1a0), {
   onEnter(args) {
    if (!sample || irq) return;
    this.op = [sample.pc.length, args[0].toUInt32(), cycles.readS32()];
    sample.ops.push(this.op);
   },
   onLeave() { if (this.op) this.op.push(cycles.readS32()); }
  });
 }
}
