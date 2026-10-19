import json
import subprocess
from pathlib import Path

evidence = Path('docs/architecture/delivery/all-in-one/evidence')
session = json.loads((evidence / 'runtime-ownership.json').read_text())['browser_session']
records = []

def ui(*args):
    p = subprocess.run(['agent-browser', '--session', session, *args], capture_output=True, text=True, timeout=40)
    records.append({'command': list(args), 'exit': p.returncode, 'output': p.stdout.strip(), 'error': p.stderr.strip()})
    if p.returncode:
        raise RuntimeError(p.stderr or p.stdout)
    return p.stdout.strip()

def button(name):
    ui('find', 'role', 'button', 'click', '--name', name, '--exact')

def verify(name, expression):
    if ui('eval', 'Boolean(' + expression + ')') != 'true':
        raise AssertionError(name)
    records.append({'assertion': name, 'pass': True})

try:
    ui('open', 'http://127.0.0.1:19084/?qa=keyboard-final#integrations')
    ui('set', 'viewport', '375', '900')
    ui('errors', '--clear')
    ui('wait', '--fn', 'document.querySelectorAll(".provider-card").length===19')
    button('Releases')
    ui('press', 'Shift+Tab')
    verify('initial reverse Tab remains in modal', 'document.querySelector("[role=dialog]").contains(document.activeElement)')
    ui('press', 'Tab')
    verify('forward boundary wraps to first enabled control', 'document.activeElement.getAttribute("aria-label")==="关闭"')
    for _ in range(8):
        ui('press', 'Tab')
        verify('Tab remains within modal', 'document.querySelector("[role=dialog]").contains(document.activeElement)')
    ui('eval', 'window.__qaOriginalFetch=window.fetch;window.fetch=async function(...args){const response=await window.__qaOriginalFetch(...args);if(String(args[0]).includes("/integrations/github/run"))await new Promise(resolve=>setTimeout(resolve,3000));return response;}')
    button('运行 action')
    verify('controlled latency produces disabled busy submit', 'document.querySelector("[role=dialog] button[type=submit], [role=dialog] .form-actions button:last-child").disabled')
    ui('focus', '[role=dialog] .form-actions button[type=button]')
    ui('press', 'Tab')
    verify('busy disabled submit is skipped and focus stays contained', 'document.activeElement.getAttribute("aria-label")==="关闭"')
    ui('wait', '--fn', 'document.querySelectorAll("[role=dialog] .execution-items li").length>0')
    ui('eval', 'window.fetch=window.__qaOriginalFetch;delete window.__qaOriginalFetch')
    ui('focus', '[role=dialog] summary')
    ui('press', 'Tab')
    verify('result summary participates in normal Tab sequence', 'document.activeElement.matches("[role=dialog] .form-actions button")')
    ui('press', 'Escape')
    verify('Escape closes and returns focus to trigger', '!document.querySelector("[role=dialog]") && document.activeElement.innerText==="Releases"')
    button('Files')
    ui('wait', '--fn', '!document.querySelector(".spinner")')
    ui('focus', '.topbar button')
    ui('press', 'Tab')
    verify('file upload is reachable through Tab', 'document.activeElement.matches("input[type=file]")')
    verify('upload has accessible name and visible affordance focus ring', 'document.activeElement.getAttribute("aria-label")==="上传文件" && getComputedStyle(document.querySelector(".file-upload")).outlineStyle!=="none"')
    ui('eval', 'window.__qaUploadClick=false;document.querySelector("input[type=file]").addEventListener("click",event=>{window.__qaUploadClick=event.isTrusted},{once:true})')
    ui('press', 'Enter')
    verify('native file control activates through keyboard', 'window.__qaUploadClick===true')
    ui('press', 'Escape')
    ui('screenshot', str(evidence / 'keyboard-upload-focus.png'))
    ui('errors')
    completed = True
finally:
    (evidence / 'keyboard-qa.json').write_text(json.dumps({'completed': locals().get('completed', False), 'binding': json.loads((evidence / 'source-binding.json').read_text()), 'note': 'busy submit uses a 3-second delay around the actual Demo fetch, then restores native fetch; file chooser activation observes a trusted native click', 'records': records}, ensure_ascii=False, indent=2))
    print('Recorded', len(records), 'keyboard records')
