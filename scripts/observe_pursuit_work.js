// Insert into the pinned November observer. Count outer normal-core work,
// including nested calls. Keep the position of cursor I/O within each
// service, but leave its delay and the transfer debit to the replay.
let active = false, helpers = 0, depth = 0;
const left = address(0x4349f0);
const balance = () => Math.max(0, cycles.readS32() + left.readS32());
const current = () => active && helpers <= 331 ? events[events.length-1] : null;
if (CONFIG.observe) {
 Interceptor.attach(address(0xdb690), {
  onEnter() {
   const ah = registers.add(1).readU8(), sp = registers.add(16).readU16();
   if (ah === 44 && (sp === 37644 || sp === 37642)) helpers++;
   if (ah === 44 && sp === 37670) active = true;
   if (!active || helpers > 331) return;
   if (events.length >= 50000) { dropped++; return; }
   const row = [ah, pic.readU32(), cycles.readS32(), left.readS32(),
                address(0x4349f4).readS32(), memoryGlobal.readPointer().add(0x46c).readU32(),
                registers.add(4).readU16(), registers.add(8).readU16(), sp, 0, []];
   events.push(row);
   if (ah === 63 || ah === 64) this.transfer = row;
  },
  onLeave() {
   if (this.transfer) this.transfer.push(registers.readU16());
  }
 });
 Interceptor.attach(address(0x84da4), {
  onEnter() {
   if (depth++ !== 0) return;
   this.row = current();
   if (this.row) this.start = balance();
  },
  onLeave() {
   depth--;
   if (this.row) this.row[9] += this.start - balance();
  }
 });
 for (const offset of [0x26c184, 0x26c728]) {
  Interceptor.attach(address(offset), {
   onEnter(args) {
    if (depth) return;
    const row = current();
    if (row) row[10].push([row[9], args[0].toUInt32()]);
   }
  });
 }
}
