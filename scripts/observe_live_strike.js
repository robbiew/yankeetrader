// The final mobile candidate is helper 39 in both exposed hunt worlds.
// Restrict the instruction probe to player reads in that interval.
if (CONFIG.observe) {
 let hook = null;
 Interceptor.attach(address(0xdb690), {onEnter() {
  if (hook) { hook.detach(); hook = null; }
  const row = current();
  if (!row || helpers !== 39 || row[8] !== 37612 || row[0] !== 63) return;
  const samples = [];
  row.push(samples);
  hook = Interceptor.attach(address(0x84e14), function() {
   const pc = this.context.x1.toUInt32();
   // Fighter test, RND call (program offset 5a25), settlement.
   if (pc !== 0x7390 && pc !== 0x7455 && pc !== 0x749e) return;
   const ds = address(0x46283e).readU16() * 16;
   samples.push([pc, (pic.readU32()+1)*2000000 - cycles.readS32() - left.readS32(),
                 memoryGlobal.readPointer().add(ds+0x234).readU32()]);
  });
 }});
}
