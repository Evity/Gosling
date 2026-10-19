import hashlib
import json
import struct
import subprocess
from pathlib import Path

evidence = Path('docs/architecture/delivery/all-in-one/evidence')
owned = json.loads((evidence / 'runtime-ownership.json').read_text())
session = owned['browser_session']
destination = evidence / 'screenshots'
destination.mkdir(exist_ok=True)
labels = [('overview', 'Overview'), ('integrations', 'Integrations'), ('commerce', 'Commerce / Orders'), ('billing', 'Billing'), ('notifications', 'Notifications'), ('ai', 'AI'), ('supabase', 'Supabase'), ('files', 'Files'), ('games', 'Games'), ('activity', 'Activity')]
packet = {'binding': json.loads((evidence / 'source-binding.json').read_text()), 'date': '2026-10-09', 'surface': 'native production Go-served React build', 'references': 'DESIGN.md only; no external screenshot or pixel-match target', 'pages': [key for key, _ in labels], 'viewports': [375, 768, 1280], 'captures': [], 'commands': []}

def ui(*args):
    result = subprocess.run(['agent-browser', '--session', session, *args], capture_output=True, text=True, timeout=40)
    packet['commands'].append({'args': list(args), 'exit': result.returncode, 'error': result.stderr.strip()})
    if result.returncode:
        raise RuntimeError(result.stderr or result.stdout)
    return result.stdout.strip()

def evaluate(expression):
    value = json.loads(ui('eval', 'JSON.stringify(' + expression + ')'))
    return json.loads(value) if isinstance(value, str) else value

def capture(key, width, state, full=False):
    path = destination / f'{width}-{key}-{state}.png'
    args = ['screenshot', str(path)] + (['--full'] if full else [])
    ui(*args)
    data = path.read_bytes()
    if data[:8] != b'\x89PNG\r\n\x1a\n':
        raise AssertionError('Invalid PNG: ' + str(path))
    image_width, image_height = struct.unpack('>II', data[16:24])
    if image_width != width or (not full and image_height != 900):
        raise AssertionError('Incorrect screenshot dimensions: ' + str(path))
    geometry = evaluate('({viewport:innerWidth,documentWidth:document.documentElement.scrollWidth,documentHeight:document.documentElement.scrollHeight,scrollY,heading:document.querySelector("h1")?.innerText,active:document.querySelector("nav [aria-current=page]")?.getAttribute("aria-label"),dialog:document.querySelector("[role=dialog]")?.getAttribute("aria-label"),scripts:[...document.scripts].map(s=>s.src),fonts:document.fonts.status})')
    packet['captures'].append({'path': str(path), 'page': key, 'state': state, 'viewport': [width, 900], 'image': [image_width, image_height], 'full_page': full, 'sha256': hashlib.sha256(data).hexdigest(), 'bytes': len(data), 'geometry': geometry})
    if geometry['documentWidth'] > width:
        raise AssertionError(f'Horizontal page overflow: {key} at {width}')

try:
    ui('open', 'http://127.0.0.1:19084/?qa=complete-captures#overview')
    ui('console', '--clear')
    ui('errors', '--clear')
    for width in [375, 768, 1280]:
        ui('set', 'viewport', str(width), '900')
        for key, label in labels:
            ui('find', 'role', 'button', 'click', '--name', label, '--exact')
            ui('wait', '--fn', '!document.querySelector(".spinner") && document.fonts.status === "loaded"')
            ui('eval', 'window.scrollTo(0,0)')
            capture(key, width, 'page')
            # Full page records every rendered section; fixed viewport records readability.
            capture(key, width, 'full', full=True)
        ui('find', 'role', 'button', 'click', '--name', 'Integrations', '--exact')
        ui('wait', '--fn', 'document.querySelectorAll(".provider-card").length===19')
        ui('find', 'role', 'button', 'click', '--name', 'Releases', '--exact')
        capture('integrations', width, 'action-form')
        ui('find', 'role', 'button', 'click', '--name', '运行 action', '--exact')
        ui('wait', '--fn', 'document.querySelectorAll("[role=dialog] .execution-items li").length>0')
        capture('integrations', width, 'demo-result')
        ui('press', 'Escape')
        if evaluate('Boolean(document.querySelector("[role=dialog]"))'):
            raise AssertionError('Escape did not close dialog')
    packet['runtime_errors'] = ui('errors')
    packet['console'] = ui('console')
    packet['completed'] = True
finally:
    (evidence / 'visual-capture.json').write_text(json.dumps(packet, ensure_ascii=False, indent=2))
    print('Captured', len(packet['captures']), 'screenshots; completed', packet.get('completed', False))
