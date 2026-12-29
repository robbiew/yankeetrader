const boot=[];
if(CONFIG.observe){
 for(const [k,o] of [[1,0x26c184],[2,0x26c728]]) Interceptor.attach(address(o),{
 onEnter(args){if(events.length>=26&&events.length<=122){this.r=[events.length,k,args[0].toUInt32()&65535,pic.readU32(),cycles.readS32(),left.readS32()];boot.push(this.r)}},
 onLeave(){if(this.r)this.r.push(cycles.readS32(),left.readS32())}
 });
 Interceptor.attach(address(0xdb690),{onEnter(){if(events.length===124)events[0].push(boot)}});
}
