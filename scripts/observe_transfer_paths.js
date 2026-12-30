// Append to observe_port_transfer.js. Observe normal-core exits and IRQ0
// nesting only in the four intervals from write seek through date entry.
if (CONFIG.observe) {
 const paths = [];
 let row, depth = 0;
 Interceptor.attach(address(0xdb690), {
  onEnter() {
   const i = events.length-1;
   row = null;
   if (i >= 886 && i <= 6877 && (i-886)%6 < 4) {
    row = [i, [], []];
    paths.push(row);
   }
   if (i === 6878) events[0].push(paths);
  }
 });
 Interceptor.attach(address(0x84da4), {
  onEnter() {
   if (!row) return;
   this.r = row;
   this.start = cycles.readS32();
   this.left = left.readS32();
  },
  onLeave() {
   if (this.r) this.r[1].push([this.start,this.left,cycles.readS32(),left.readS32()]);
  }
 });
 Interceptor.attach(address(0xc6a90), {
  onEnter(args) {
   const vector = args[0].toUInt32();
   if (vector === 8 || depth) {
    depth++;
    if (row) row[2].push([vector,pic.readU32(),cycles.readS32(),left.readS32()]);
   }
  }
 });
 Interceptor.attach(address(0xc7838), {
  onEnter() {
   if (!depth) return;
   depth--;
   if (row) row[2].push([-1,pic.readU32(),cycles.readS32(),left.readS32()]);
  }
 });
}
