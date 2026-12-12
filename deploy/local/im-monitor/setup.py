"""Provision read-only monitoring for an existing local OpenIM Server checkout."""
import base64
import json
import os
from pathlib import Path
import secrets
import subprocess
import sys
import time
import urllib.request
import urllib.error

root = Path(sys.argv[1]).resolve()
backend_config = Path(sys.argv[2]) if len(sys.argv) > 2 else Path(__file__).resolve().parents[3] / "server/config.yaml"
viewer = subprocess.check_output([
    "ruby", "-ryaml", "-e",
    'v = YAML.safe_load(File.read(ARGV.fetch(0))).dig("im", "monitor-password"); '
    'abort "Set im.monitor-password in the backend YAML" unless v.is_a?(String) && !v.empty?; print v',
    str(backend_config),
], text=True)
spec = json.loads(subprocess.check_output(["docker", "inspect", "openim-server-local"]))[0]
networks = spec["NetworkSettings"]["Networks"]
network = os.environ.get("IM_DOCKER_NETWORK") or next(iter(networks))
config_dir = Path.home() / "Library/Application Support" if sys.platform == "darwin" else Path(os.environ.get("XDG_CONFIG_HOME", Path.home()/".config"))
config_dir = config_dir / "live-gin-vue-admin"
config_dir.mkdir(mode=0o700, parents=True, exist_ok=True)
directory = config_dir / "monitor"
directory.mkdir(mode=0o700, exist_ok=True)

def credential(path):
    if not path.exists():
        with open(os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600), "w") as f:
            json.dump({"password": secrets.token_urlsafe(42)}, f)
    if path.stat().st_mode & 0o077:
        raise ValueError("Credentials must be owner-only")
    return json.loads(path.read_text())["password"]

admin = credential(directory/"admin.json")
dashboard = (root/"config/grafana-template/Demo.json").read_text().replace("${DS_PROMETHEUS}", "openim")
(directory/"dashboard.json").write_text(dashboard)
# Preserve the job names used in the official dashboard and target the IM Docker network.
prom = (root/"config/prometheus.yml").read_text().split("  - job_name: openimserver-openim-api", 1)[1]
prom = "global:\n  scrape_interval: 15s\nscrape_configs:\n  - job_name: openimserver-openim-api"+prom.replace("127.0.0.1:10002","openim-server-local:10002")
(directory/"prometheus.yml").write_text(prom)
(directory/"datasource.yml").write_text("apiVersion: 1\ndatasources:\n  - name: Prometheus\n    uid: openim\n    type: prometheus\n    access: proxy\n    url: http://prometheus:9090\n    isDefault: true\n    editable: false\n")
(directory/"provider.yml").write_text("apiVersion: 1\nproviders:\n  - name: OpenIM\n    orgId: 1\n    type: file\n    disableDeletion: true\n    options:\n      path: /var/lib/openim\n")
for name in ("dashboard.json","prometheus.yml","datasource.yml","provider.yml"):
    (directory/name).chmod(0o644)

env=dict(os.environ,IM_MONITOR_DIR=str(directory),IM_GRAFANA_ADMIN_PASSWORD=admin,IM_DOCKER_NETWORK=network)
subprocess.run(["docker","compose","-f",str(Path(__file__).with_name("compose.yaml")),"up","-d","--pull","missing"],env=env,check=True)
base="http://127.0.0.1:13000/api/im/dashboard"
def request(path, data=None, user="admin", password=admin):
    headers={"Authorization":"Basic "+base64.b64encode((user+":"+password).encode()).decode(),"Content-Type":"application/json"}
    req=urllib.request.Request(base+path,headers=headers,data=json.dumps(data).encode() if data else None)
    with urllib.request.urlopen(req,timeout=4) as response: return json.load(response)

for attempt in range(60):
    try:
        if request("/api/health").get("database")=="ok": break
    except (OSError,ValueError): pass
    time.sleep(1)
else: raise RuntimeError("Grafana did not start")

try: existing=request("/api/users/lookup?loginOrEmail=im-viewer")
except urllib.error.HTTPError as e:
    if e.code!=404: raise
    request("/api/admin/users",{"name":"IM Monitor","login":"im-viewer","email":"im-viewer@localhost.invalid","password":viewer})
actual=request("/api/user",user="im-viewer",password=viewer)
orgs=request("/api/user/orgs",user="im-viewer",password=viewer)
if actual.get("isGrafanaAdmin") or not orgs or any(o["role"]!="Viewer" for o in orgs):
    raise RuntimeError("Monitoring account must have the Viewer role")
print("Local OpenIM monitoring is ready.")
