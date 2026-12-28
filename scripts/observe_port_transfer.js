'use strict';
const module = Process.mainModule;
const address = offset => module.base.add(offset);
const registers = address(0x462720);
const memoryGlobal = address(0x1477e80), pic = address(0x1477e88), cycles = address(0x462868);
const libc = name => Module.getGlobalExportByName(name);
const creat = new NativeFunction(libc('creat'),'int',['pointer','int']);
const close = new NativeFunction(libc('close'),'int',['int']);
const write = new NativeFunction(libc('write'),'long',['int','pointer','ulong']);
const hex=(p,n)=>Array.from(new Uint8Array(p.readByteArray(n))).map(x=>x.toString(16).padStart(2,'0')).join('');
const events=[],errors=[];let dropped=0,flushed=false;
const prologue=hex(address(0xdb690),32);
function uuid(){
 let at=module.base.add(32);const count=module.base.add(16).readU32();
 for(let i=0;i<count;i++){const cmd=at.readU32(),size=at.add(4).readU32();
  if(cmd===0x1b){const h=hex(at.add(8),16);return [h.slice(0,8),h.slice(8,12),h.slice(12,16),h.slice(16,20),h.slice(20)].join('-').toUpperCase();}
  at=at.add(size);
 }throw new Error('missing MachO UUID');
}
const identity={name:module.name,path:module.path,base:module.base.toString(),size:module.size,arch:Process.arch,platform:Process.platform,uuid:uuid(),prologue};
if(identity.arch!=='arm64'||identity.platform!=='darwin'||identity.uuid!=='99925547-DF4F-37C0-9866-58B2CF101BFB'||
   prologue!=='fc6fbaa9fa6701a9f85f02a9f65703a9f44f04a9fd7b05a9fd430191ffc314d1')throw new Error('unsupported host binary');
// Sample DOS_21Handler directly across the 999 write/read pairs.
// The guest's AX return is the byte count. CPU_IODelayRemoved is
// sampled as a difference because the host resets it periodically.
const left=address(0x4349f0), rate=address(0x4349f4);
const removed=address(0x462870);
let clocks=0;
if(CONFIG.observe)Interceptor.attach(address(0xdb690),{
 onEnter(){
  if(clocks>=2008)return;
  const ah=registers.add(1).readU8();
  if(ah>=42 && ah<=45)clocks++;
  if(events.length>=7000){dropped++;return;}
  const call=[ah,pic.readU32(),cycles.readS32(),left.readS32(),rate.readS32()];
  events.push(call);
  if(clocks>=10 && (ah===63 || ah===64)){
   this.call=call;
   this.start=removed.readU64();
  }
 },
 onLeave(){
  if(this.call)this.call.push(registers.readU16(),pic.readU32(),cycles.readS32(),
                             left.readS32(),removed.readU64().sub(this.start).toNumber());
 }
});
function flush(code){
 if(flushed)return;flushed=true;
 const text=JSON.stringify({recipe:'port-transfer-v1',observe:CONFIG.observe,module:identity,exit_code:code,events,errors,dropped})+'\n';
 const bytes=Memory.allocUtf8String(text);const fd=creat(Memory.allocUtf8String(CONFIG.output),0o600);
 if(fd<0)throw new Error('trace creat failed');
 const count=write(fd,bytes,text.length);close(fd);
 send({kind:'flushed',exit_code:code,bytes:Number(count),expected_bytes:text.length,events:events.length,errors:errors.length,dropped});
}
for(const name of ['exit','_exit'])try{Interceptor.attach(libc(name),{onEnter(args){flush(args[0].toInt32());}});}catch(e){errors.push(String(e));}
send({kind:'ready',module:identity,observe:CONFIG.observe});
