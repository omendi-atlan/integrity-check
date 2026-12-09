import hashlib,json,os,subprocess,sys,tempfile,unittest
from pathlib import Path
from integrity_check import compare,digest,load,save

class Tests(unittest.TestCase):
 def setUp(self):
  self.tmp=tempfile.TemporaryDirectory(); self.root=Path(self.tmp.name); self.key=b"x"*32
 def tearDown(self): self.tmp.cleanup()
 def test_sha256(self):
  p=self.root/"x.log"; p.write_bytes(b"hello")
  self.assertEqual(digest(p)["sha256"],hashlib.sha256(b"hello").hexdigest())
 def test_diff(self):
  old={"a":{"sha256":"1"},"b":{"sha256":"2"}}
  new={"a":{"sha256":"1"},"b":{"sha256":"3"},"c":{"sha256":"4"}}
  self.assertEqual(compare(old,new),{"unmodified":["a"],"modified":["b"],"added":["c"],"deleted":[]})
 def test_hmac_tamper_and_mode(self):
  p=self.root/"base.json"; data={"format_version":1,"root_path":str(self.root),"entries":{}}
  save(p,data,self.key); self.assertEqual(p.stat().st_mode&0o777,0o600); self.assertEqual(load(p,self.key)["entries"],{})
  doc=json.loads(p.read_text()); doc["entries"]["fake"]={}; p.write_text(json.dumps(doc))
  with self.assertRaisesRegex(Exception,"HMAC mismatch"): load(p,self.key)
 def test_cli_flow_and_single_file(self):
  logs=self.root/"logs"; logs.mkdir(); f=logs/"app.log"; f.write_text("ok")
  env={**os.environ,"INTEGRITY_CHECK_HMAC_KEY":"secret-key-at-least-32-bytes-long"}
  def run(*args): return subprocess.run([sys.executable,"integrity_check.py",*map(str,args)],cwd=Path(__file__).parents[1],env=env,text=True,capture_output=True)
  base=self.root/"base.json"; self.assertEqual(run("init",logs,"--baseline",base).returncode,0)
  self.assertEqual(run("check",f,"--baseline",base).returncode,0)
  f.write_text("tampered"); self.assertEqual(run("check",logs,"--baseline",base).returncode,1)
  self.assertEqual(run("update",logs,"--baseline",base).returncode,0)
  self.assertEqual(run("check",logs,"--baseline",base).returncode,0)

if __name__=="__main__": unittest.main()
