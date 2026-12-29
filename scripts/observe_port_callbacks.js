// Append to observe_port_transfer.js. Snapshot the event list before
// the first dispatch with positive budget after each port transfer.
const queue = address(0x2009308);
function nodes() {
 const out = [];
 for (let p=queue.readPointer(); !p.isNull(); p=p.add(24).readPointer()) {
  if (out.length>=64) throw new Error('unexpected queue size');
  out.push([p.add(16).readPointer().sub(module.base).toUInt32(),
            p.add(8).readU32(), hex(p,8)]);
 }
 return out;
}
if (CONFIG.observe) Interceptor.attach(address(0x26b4e0), {
 onEnter() {
  if (events.length<888 || events.length>6878) return;
  const row=events[events.length-1];
  if (row.length!==10 || cycles.readS32()+left.readS32()<=0) return;
  const vga=address(0x449a68);
  row.push(nodes(),vga.add(0xc0).readU32(),vga.add(0xb0).readU32(),
           hex(vga.add(0x160),8),hex(vga.add(0x140),8));
 }
});
