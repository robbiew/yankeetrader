// Append to observe_port_transfer.js. Count normal-core work between
// setup/clock calls, excluding failed post-decrements and tracking IRQ0.
if (CONFIG.observe) {
 const paths = [];
 let depth = 0, irq = 0, row;
 Interceptor.attach(address(0xdb690), {
  onEnter() {
   const i = events.length-1;
   row = null;
   if (i >= 122 && (i < 884 || (i <= 6878 && (i-884)%6 < 2))) {
    row = [i,0,0,[],[],[]];
    paths.push(row);
   }
   if (i === 6879 && events[0].length === 5) events[0].push(paths);
  }
 });
 Interceptor.attach(address(0x84da4), {
  onEnter() {
   if (depth++ || !row) return;
   this.r = row; row.start = cycles.readS32();
   this.start = cycles.readS32()+left.readS32();
  },
  onLeave() {
   depth--;
   if (!this.r) return;
   const end = cycles.readS32();
   this.r[1] += this.start-end-left.readS32()-(end<0);
   if (end<0) this.r[2]++;
   if (end < -1) this.r[4].push([this.r[1],end,left.readS32()]);
  }
 });
 Interceptor.attach(address(0x9f1a0), {
  onEnter(args) {
   if (!row || depth!==1 || row[0]<884 || args[0].toUInt32()!==25) return;
   this.x = cycles.readS32();
   this.op = args[0].toUInt32();
  },
  onLeave() {
   if (this.x!==undefined && cycles.readS32()!==this.x)
    row[5].push([this.op,row[1]+row.start-this.x,this.x-cycles.readS32()]);
  }
 });
 Interceptor.attach(address(0xc6a90), {
  onEnter(args) {
   const v = args[0].toUInt32();
   if (v === 8 || irq) {
    irq++;
    if (row) row[3].push([v,pic.readU32(),cycles.readS32(),left.readS32()]);
   }
  }
 });
 Interceptor.attach(address(0xc7838), {
  onEnter() {
   if (!irq) return;
   irq--;
   if (row) row[3].push([-1,pic.readU32(),cycles.readS32(),left.readS32()]);
  }
 });
}
