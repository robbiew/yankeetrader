// Append to observe_port_transfer.js. Pre-scan VGA cursor writes only.
if (CONFIG.observe) {
 const writes = [];
 Interceptor.attach(address(0x26c184), {
  onEnter(args) {
   const i=events.length-1, port=args[0].toUInt32() & 65535;
   if (i<122 || i>=884 || (port!==980 && port!==981)) return;
   this.entry=[i,port,pic.readU32(),cycles.readS32(),left.readS32()];
   writes.push(this.entry);
  },
  onLeave() { if (this.entry) this.entry.push(cycles.readS32()); }
 });
 Interceptor.attach(address(0xdb690), {
  onEnter() { if (events.length===886) events[0].push(writes); }
 });
}
