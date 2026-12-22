#!/usr/bin/env python3
"""Offline RPM v4 writer for Ease's small, regular-file-only payload."""
import argparse, gzip, hashlib, os, struct, time, subprocess, re
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]; HERE=Path(__file__).resolve().parent
NAME='ease-app-manager'; VERSION='0.2.0'; RELEASE='1'; ARCH='x86_64'
parser=argparse.ArgumentParser(description="Build an unsigned x86-64 RPM from the locally compiled Ease binary.")
parser.add_argument('--target', choices=['fedora','suse'], default='fedora')
parser.add_argument('--output-dir', type=Path, default=ROOT.parent)
args=parser.parse_args()
if args.target == 'suse': RELEASE='1.suse'
# Refuse to label a non-x86-64 binary as x86-64.
elf=(ROOT/'ease').read_bytes()[:20]
if len(elf)<20 or elf[:6]!=b'\x7fELF\x02\x01' or struct.unpack_from('<H',elf,18)[0]!=62:
    parser.error('Build the x86-64 Linux executable first.')
versions=re.findall(r'GLIBC_(\d+(?:\.\d+)+)', subprocess.check_output(['objdump','-T',str(ROOT/'ease')],text=True))
if not versions: parser.error('Cannot determine required glibc version.')
libc_version=max(versions,key=lambda v:tuple(map(int,v.split('.'))))
STAMP=int(os.environ.get('SOURCE_DATE_EPOCH', time.time()))
files={
 '/usr/share/plasma/kickeractions/ease-remove-kicker.desktop': (HERE/'ease-remove-kicker.desktop',0o644),
 '/usr/bin/ease': (ROOT/'ease',0o755),
 '/usr/bin/ease-enable-menu': (HERE/'ease-enable-menu',0o755),
 '/etc/xdg/autostart/ease-enable-menu.desktop': (HERE/'ease-enable-menu.desktop',0o644),
 '/usr/share/gnome-shell/extensions/ease-remove@ease.local/extension.js': (HERE/'gnome-extension/extension.js',0o644),
 '/usr/share/gnome-shell/extensions/ease-remove@ease.local/metadata.json': (HERE/'gnome-extension/metadata.json',0o644),
 '/usr/bin/ease-associate': (HERE/'ease-associate',0o755),
 '/usr/libexec/ease-register-sessions': (HERE/'ease-register-sessions',0o755),
 '/usr/share/applications/ease-app-manager.desktop': (HERE/'ease-app-manager.desktop',0o644),
 '/usr/share/icons/hicolor/scalable/apps/ease-app-manager.svg': (ROOT/'scripts/ease.svg',0o644),
 '/usr/share/mime/packages/ease-app-manager.xml': (HERE/'ease-app-manager.xml',0o644),
 '/etc/xdg/autostart/ease-associate.desktop': (HERE/'ease-associate.desktop',0o644),
 '/usr/share/doc/ease-app-manager/README.md': (ROOT/'README.md',0o644),
}
# Format reference: https://rpm.org/docs/4.20.x/manual/tags.html and RPM header format.
def pad(n,a): return (-n)%a
def header(region, tags):
    data=bytearray(); idx=[]
    for tag,(typ,val) in sorted(tags.items()):
        if typ in (3,4,5):
            v=val if isinstance(val,list) else [val]; width={3:2,4:4,5:8}[typ]; data.extend(b'\0'*pad(len(data),width)); raw=struct.pack('>'+{3:'H',4:'I',5:'Q'}[typ]*len(v),*v); count=len(v)
        elif typ in (6,8,9):
            v=val if isinstance(val,list) else [val]; raw=b''.join(x.encode()+b'\0' for x in v); count=len(v)
        elif typ in (1,2,7): raw=val; count=len(raw)
        else: raise ValueError(typ)
        idx.append(struct.pack('>IIiI',tag,typ,len(data),count)); data.extend(raw)
    n=len(idx)+1; trailer=struct.pack('>IIiI',region,7,-16*n,16)
    first=struct.pack('>IIiI',region,7,len(data),16); data.extend(trailer)
    return b'\x8e\xad\xe8\x01\0\0\0\0'+struct.pack('>II',n,len(data))+first+b''.join(idx)+data

def cpio_entry(path, data, mode, ino):
    name=path.encode()+b'\0'; fields=[ino,mode,0,0,1,STAMP,len(data),0,0,0,0,len(name),0]
    h=b'070701'+b''.join(f'{v:08x}'.encode() for v in fields)+name
    return h+b'\0'*pad(len(h),4)+data+b'\0'*pad(len(data),4)
paths=sorted(files); contents=[files[p][0].read_bytes() for p in paths]; modes=[0o100000|files[p][1] for p in paths]; n=len(paths)
raw=b''.join(cpio_entry('.'+p,d,m,i+1) for i,(p,d,m) in enumerate(zip(paths,contents,modes)))+cpio_entry('TRAILER!!!',b'',0,n+1)
payload=gzip.compress(raw,compresslevel=9,mtime=0)
dirs=sorted({str(Path(p).parent)+'/' for p in paths}); evr=VERSION+'-'+RELEASE
# Explicit runtime dependencies, including GTK which is loaded dynamically.
req=[('gtk3',0,''),('glibc',12,libc_version),('polkit',0,''),('/usr/bin/pkexec',0,''),('rpm',0,''),('dnf',0,''),('python3',0,''),('shared-mime-info',0,''),('desktop-file-utils',0,''),('util-linux',0,''),('xdg-utils',0,''),('xz',0,''),('zstd',0,''),('squashfs-tools',0,''),('/bin/sh',0,''),('rpmlib(CompressedFileNames)', 16777226,'3.0.4-1'),('rpmlib(PayloadFilesHavePrefix)',16777226,'4.0-1'),('rpmlib(FileDigests)',16777226,'4.6.0-1')]
if args.target == 'suse':
    req=[({'gtk3':'libgtk-3-0','dnf':'zypper','squashfs-tools':'squashfs'}.get(name,name),flags,version) for name,flags,version in req]
req.sort(); sha=lambda data:hashlib.sha256(data).hexdigest()
tags={100:(8,['C']),1000:(6,NAME),1001:(6,VERSION),1002:(6,RELEASE),1004:(9,['Native Linux application installer and manager']),1005:(9,['Ease is a native Go and GTK application for managing and installing Linux applications. Registers supported package and archive formats with the desktop.']),1006:(4,STAMP),1007:(6,'ease-offline-builder'),1009:(4,sum(map(len,contents))),1014:(6,'Unspecified'),1016:(9,['Applications/System']),1021:(6,'linux'),1022:(6,ARCH),1024:(6,(HERE/'post.sh').read_text()),1026:(6,(HERE/'postun.sh').read_text()),1028:(4,list(map(len,contents))),1030:(3,modes),1033:(3,[0]*n),1034:(4,[STAMP]*n),1035:(8,[sha(d) for d in contents]),1036:(8,['']*n),1037:(4,[2 if '/doc/' in p else 0 for p in paths]),1039:(8,['root']*n),1040:(8,['root']*n),1044:(6,NAME+'-'+evr+'.src.rpm'),1045:(4,[0xffffffff]*n),1047:(8,[NAME,NAME+'(x86-64)']),1048:(4,[r[1] for r in req]),1049:(8,[r[0] for r in req]),1050:(8,[r[2] for r in req]),1086:(8,['/bin/sh']),1088:(8,['/bin/sh']),1095:(4,[1]*n),1096:(4,list(range(1,n+1))),1097:(8,['']*n),1112:(4,[8,8]),1113:(8,[evr,evr]),1116:(4,[dirs.index(str(Path(p).parent)+'/') for p in paths]),1117:(8,[Path(p).name for p in paths]),1118:(8,dirs),1124:(6,'cpio'),1125:(6,'gzip'),1126:(6,'9'),5011:(4,8),5062:(6,'utf-8'),5092:(8,[sha(payload)]),5093:(4,8),5097:(8,[sha(raw)])}
main=header(63,tags)
sig=header(62,{269:(6,hashlib.sha1(main).hexdigest()),273:(6,sha(main)),1000:(4,len(main)+len(payload)),1004:(7,hashlib.md5(main+payload).digest()),1007:(4,len(raw))})
lead=struct.pack('>4sBBHH66sHH16s',b'\xed\xab\xee\xdb',3,0,0,1,(NAME+'-'+evr).encode(),1,5,b'\0'*16)
assert len(lead)==96
args.output_dir.mkdir(parents=True,exist_ok=True)
out=args.output_dir/f'{NAME}-{evr}.{ARCH}.rpm'; out.write_bytes(lead+sig+b'\0'*pad(len(sig),8)+main+payload)
print(out, out.stat().st_size, sha(out.read_bytes()))
