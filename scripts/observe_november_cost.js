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
// Read the host cycle budget and BIOS tick before each DOS clock service.
if(CONFIG.observe)Interceptor.attach(address(0xdb690),{
 onEnter(){
  const ah=registers.add(1).readU8();
  if(ah<42||ah>45)return;
  if(events.length>=3000){dropped++;return;}
  try{
   events.push([ah,pic.readU32(),cycles.readS32(),address(0x4349f0).readS32(),
                address(0x4349f4).readS32(),memoryGlobal.readPointer().add(0x46c).readU32()]);
  }catch(e){errors.push(String(e));}
 }
});
function flush(code){
 if(flushed)return;flushed=true;
 const text=JSON.stringify({recipe:'november-cost-v1',observe:CONFIG.observe,module:identity,exit_code:code,events,errors,dropped})+'\n';
 const bytes=Memory.allocUtf8String(text);const fd=creat(Memory.allocUtf8String(CONFIG.output),0o600);
 if(fd<0)throw new Error('trace creat failed');
 const count=write(fd,bytes,text.length);close(fd);
 send({kind:'flushed',exit_code:code,bytes:Number(count),expected_bytes:text.length,events:events.length,errors:errors.length,dropped});
}
for(const name of ['exit','_exit'])try{Interceptor.attach(libc(name),{onEnter(args){flush(args[0].toInt32());}});}catch(e){errors.push(String(e));}
send({kind:'ready',module:identity,observe:CONFIG.observe});
