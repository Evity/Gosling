import json,os,subprocess,signal,sys
from pathlib import Path
root=Path(json.loads(Path('docs/architecture/delivery/all-in-one/evidence/runtime-ownership.json').read_text())['temporary_root'])
protected='--protected' in sys.argv
port=19085 if protected else 19084
env=os.environ.copy()
for line in Path('.env.example').read_text().splitlines():
    if '=' in line and not line.startswith('#'): env.pop(line.split('=',1)[0].strip(),None)
env.update(HOST='127.0.0.1',PORT=str(port),GIN_MODE='release',GOSLING_DATA_DIR=str(root/('protected-data' if protected else 'data')),GOSLING_APP_URL='http://127.0.0.1:'+str(port),GOSLING_ALLOW_LIVE='false' if protected else 'true',STRIPE_WEBHOOK_SECRET='whsec_local_qa_fixture',NO_PROXY='localhost,127.0.0.1,::1,api.github.com',no_proxy='localhost,127.0.0.1,::1,api.github.com')
if protected: env['GOSLING_ADMIN_TOKEN']='learning-admin-token'
p=subprocess.Popen([str(root/'gosling')],env=env)
(root/('protected-process.json' if protected else 'process.json')).write_text(json.dumps({'pid':p.pid,'port':port}))
signal.signal(signal.SIGTERM,lambda *_:p.terminate())
raise SystemExit(p.wait())
