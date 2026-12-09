"""Python file integrity checker: SHA-256 scanning and HMAC-authenticated baselines."""
import argparse, fnmatch, hashlib, hmac, json, os, stat, sys, tempfile
from datetime import datetime, timezone
from pathlib import Path

VERSION="1.0.0"
KEY_ENV="INTEGRITY_CHECK_HMAC_KEY"
DEFAULT_BASELINE=".integrity-check-baseline.json"

class IntegrityError(Exception): pass

def key_bytes():
    key=os.environ.get(KEY_ENV,"").encode()
    if len(key)<32: raise IntegrityError(f"{KEY_ENV} must contain at least 32 bytes; no default key is used")
    return key

def canonical(data):
    return json.dumps(data,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()

def sign(data,key):
    return hmac.new(key,canonical(data),hashlib.sha256).hexdigest()

def digest(path):
    try: fd=os.open(path,os.O_RDONLY|getattr(os,"O_NOFOLLOW",0))
    except OSError as e: raise IntegrityError(f"cannot open {path}: {e}") from e
    h=hashlib.sha256()
    with os.fdopen(fd,"rb") as f:
        before=os.fstat(f.fileno())
        if not stat.S_ISREG(before.st_mode): raise IntegrityError(f"not a regular file: {path}")
        for chunk in iter(lambda:f.read(1024*1024),b""): h.update(chunk)
        after=os.fstat(f.fileno())
    if (before.st_dev,before.st_ino,before.st_size,before.st_mtime_ns)!=(after.st_dev,after.st_ino,after.st_size,after.st_mtime_ns):
        raise IntegrityError(f"file changed while being hashed: {path}")
    return {"sha256":h.hexdigest(),"size":before.st_size,"mtime_ns":before.st_mtime_ns}

def scan(target,root,excludes):
    target,root=Path(target).absolute(),Path(root).absolute()
    try: target.relative_to(root)
    except ValueError as e: raise IntegrityError(f"target {target} is outside baseline root {root}") from e
    if not target.exists(): return {}
    if target.is_symlink(): raise IntegrityError(f"symbolic links are not followed: {target}")
    files=[]
    if target.is_file(): files=[target]
    elif target.is_dir():
        for current,dirs,names in os.walk(target,followlinks=False):
            dirs[:]=sorted(d for d in dirs if d not in {".git","__pycache__"} and not (Path(current)/d).is_symlink())
            for name in sorted(names):
                p=Path(current)/name
                if not p.is_symlink() and p.is_file(): files.append(p)
    else: raise IntegrityError(f"not a regular file or directory: {target}")
    result={}
    for p in sorted(files):
        rel=p.relative_to(root).as_posix()
        if any(part in {".git","__pycache__"} for part in Path(rel).parts): continue
        if any(fnmatch.fnmatch(rel,x) or fnmatch.fnmatch(p.name,x) for x in excludes): continue
        result[rel]=digest(p)
    return result

def save(path,payload,key):
    data=dict(payload); data["hmac_sha256"]=sign(data,key)
    raw=(json.dumps(data,indent=2,sort_keys=True)+"\n").encode()
    path=Path(path).expanduser().resolve(); path.parent.mkdir(parents=True,exist_ok=True)
    fd,tmp=tempfile.mkstemp(prefix=f".{path.name}.",suffix=".tmp",dir=path.parent)
    try:
        with os.fdopen(fd,"wb") as f:
            os.fchmod(f.fileno(),0o600); f.write(raw); f.flush(); os.fsync(f.fileno())
        os.replace(tmp,path); os.chmod(path,0o600)
        try:
            d=os.open(path.parent,os.O_RDONLY)
            try: os.fsync(d)
            finally: os.close(d)
        except OSError: pass
    except OSError as e:
        try: os.unlink(tmp)
        except OSError: pass
        raise IntegrityError(f"could not write baseline: {e}") from e

def load(path,key):
    try: data=json.loads(Path(path).read_text(encoding="utf-8"))
    except (OSError,UnicodeError,json.JSONDecodeError) as e: raise IntegrityError(f"cannot read baseline: {e}") from e
    if not isinstance(data,dict): raise IntegrityError("baseline must be a JSON object")
    sig=data.pop("hmac_sha256",None)
    if not isinstance(sig,str) or not hmac.compare_digest(sig,sign(data,key)): raise IntegrityError("baseline authentication failed (HMAC mismatch)")
    if data.get("format_version")!=1 or not isinstance(data.get("entries"),dict) or not isinstance(data.get("root_path"),str):
        raise IntegrityError("invalid baseline format")
    return data

def compare(old,new):
    a,b=set(old),set(new); changed=sorted(k for k in a&b if old[k]["sha256"]!=new[k]["sha256"])
    return {"unmodified":sorted((a&b)-set(changed)),"modified":changed,"added":sorted(b-a),"deleted":sorted(a-b)}

def main(argv=None):
    p=argparse.ArgumentParser(prog="integrity-check",description="Detect file tampering with SHA-256 baselines.")
    p.add_argument("--version",action="version",version=f"integrity-check {VERSION}")
    sub=p.add_subparsers(dest="command",required=True)
    for cmd in ("init","check","update"):
        q=sub.add_parser(cmd); q.add_argument("path",type=Path)
        q.add_argument("--baseline",type=Path,default=Path(DEFAULT_BASELINE))
        q.add_argument("--exclude",action="append",default=[])
        q.add_argument("--json",action="store_true")
    args=p.parse_args(argv)
    try:
        key=key_bytes(); target=args.path.expanduser().absolute(); baseline_path=args.baseline
        if args.command=="init":
            if not target.exists(): raise IntegrityError(f"target does not exist: {target}")
            root=target if target.is_dir() else target.parent
            entries=scan(target,root,args.exclude); now=datetime.now(timezone.utc).isoformat()
            save(baseline_path,{"format_version":1,"algorithm":"sha256","root_path":str(root.resolve()),"created_at":now,"updated_at":now,"entries":entries},key)
            print(f"Baseline created: {baseline_path}\nFiles: {len(entries)}"); return 0
        baseline=load(baseline_path,key); root=Path(baseline["root_path"]).resolve()
        try: target.relative_to(root)
        except ValueError as e: raise IntegrityError(f"target {target} is outside baseline root {root}") from e
        current=scan(target,root,args.exclude); rel=target.relative_to(root).as_posix()
        if args.command=="check":
            if target.is_dir() or (not target.exists() and rel not in baseline["entries"]):
                prefix="" if rel=="." else rel.rstrip("/")+"/"
                old={k:v for k,v in baseline["entries"].items() if not prefix or k.startswith(prefix)}
            else: old={rel:baseline["entries"][rel]} if rel in baseline["entries"] else {}
            diff=compare(old,current); changed=any(diff[k] for k in ("modified","added","deleted"))
            if args.json: print(json.dumps({"status":"modified" if changed else "unmodified",**diff},indent=2))
            else:
                print("Status: "+("Modified" if changed else "Unmodified"))
                for name in ("modified","added","deleted"):
                    if diff[name]:
                        print(f"{name.title()} ({len(diff[name])}):")
                        for item in diff[name]: print("  - "+item)
                print("Summary: "+", ".join(f"{len(diff[k])} {k}" for k in diff))
            return 1 if changed else 0
        prefix="" if rel=="." else rel.rstrip("/")+"/"; old=baseline["entries"]
        scoped=[k for k in old if not prefix or k==rel or k.startswith(prefix)]
        for k in scoped: old.pop(k,None)
        old.update(current); baseline["updated_at"]=datetime.now(timezone.utc).isoformat()
        save(baseline_path,baseline,key); print(f"Baseline updated: {baseline_path}"); return 0
    except (IntegrityError,OSError) as e:
        print(f"error: {e}",file=sys.stderr); return 2

if __name__=="__main__": raise SystemExit(main())
