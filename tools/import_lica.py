"""Convert LICA layout JSON files from a local dataset checkout into TVILY templates.

Usage: python tools/import_lica.py PATH_TO_LAYOUTS
LICA data is licensed CC BY 4.0. See templates/lica/ATTRIBUTION.md.
"""
import argparse
import json
import re
import hashlib
import math
import random
from collections import defaultdict
from pathlib import Path


def collage_text_areas(slots, layout_id):
    """Find large, nonoverlapping free rectangles around the photo layers."""
    obstacles = []
    for s in slots:
        angle = math.radians(s.get('rotation', 0))
        w = abs(s['width']*math.cos(angle)) + abs(s['height']*math.sin(angle))
        h = abs(s['height']*math.cos(angle)) + abs(s['width']*math.sin(angle))
        cx, cy = s['x']+s['width']/2, s['y']+s['height']/2
        # Leave a small gutter around each rotated photo.
        obstacles.append((max(0, math.floor(cx-w/2)-12), max(0, math.floor(cy-h/2)-12),
                          min(1080, math.ceil(cx+w/2)+12), min(1350, math.ceil(cy+h/2)+12)))
    def overlaps(a, b):
        return a[0] < b[2] and a[2] > b[0] and a[1] < b[3] and a[3] > b[1]
    def candidates():
        xs = sorted({0, 1080, *(v for b in obstacles for v in (b[0], b[2]))})
        ys = sorted({0, 1350, *(v for b in obstacles for v in (b[1], b[3]))})
        result = []
        for i, x in enumerate(xs):
            for right in xs[i+1:]:
                for j, y in enumerate(ys):
                    for bottom in ys[j+1:]:
                        box = (x, y, right, bottom)
                        if right-x >= 120 and bottom-y >= 48 and not any(overlaps(box, b) for b in obstacles):
                            result.append(box)
        return result
    layers = []
    while True:
        boxes = candidates()
        if not boxes:
            break
        x, y, right, bottom = max(boxes, key=lambda b: ((b[2]-b[0])*(b[3]-b[1]), b[2]-b[0]))
        w, h = right-x, bottom-y
        kind = 'heading' if h <= 180 or w*h < 90000 else 'caption'
        seed = hashlib.sha256(f'{layout_id}:area_{len(layers)}'.encode()).digest()
        rng = random.Random(seed)
        size = min(100, max(8, int(h*0.65))) if kind == 'heading' else min(42, max(12, int(h*0.20)))
        layers.append({'id': f'text_{len(layers)+1}', 'text': '', 'kind': kind,
                       'max_characters': 20 if kind == 'heading' else 150,
                       'x': x, 'y': y, 'width': w, 'height': h,
                       'font': rng.choice(['regular', 'bold', 'italic', 'mono']),
                       'size': size, 'color': '#FFFFFF', 'align': 'center' if kind == 'heading' else 'left',
                       'rotation': 0, 'line_spacing': 1.2})
        obstacles.append((x, y, right, bottom))
    return layers


def vary_typography(layers, layout_id, slots):
    """Choose repeatable styles and estimate a size for each text rectangle."""
    occupied = list(slots)
    for layer in layers:
        seed = hashlib.sha256(f'{layout_id}:{layer["id"]}'.encode()).digest()
        rng = random.Random(seed)
        layer['font'] = rng.choice(['regular', 'bold', 'italic', 'mono'])
        layer['align'] = rng.choice(['left', 'center', 'right'])
        layer['rotation'] = rng.choice([-6, -4, -2, 0, 0, 2, 4, 6])
        # Find free rectangles using the edges of the photo slots. Prefer a
        # rectangle near the original text position with enough room to read.
        xs = sorted({0, 1080, *(s['x'] for s in slots), *(s['x']+s['width'] for s in slots)})
        ys = sorted({0, 1350, *(s['y'] for s in slots), *(s['y']+s['height'] for s in slots)})
        candidates = []
        for i, x in enumerate(xs):
            for right in xs[i+1:]:
                for j, y in enumerate(ys):
                    for bottom in ys[j+1:]:
                        w, h = right-x, bottom-y
                        if w < 40 or h < 30 or any(x < s['x']+s['width'] and right > s['x'] and y < s['y']+s['height'] and bottom > s['y'] for s in occupied):
                            continue
                        tw, th = min(w, layer['width']), min(h, layer['height'])
                        tx = min(max(layer['x'], x), right-tw)
                        ty = min(max(layer['y'], y), bottom-th)
                        score = tw*th / (1 + math.hypot(tx-layer['x'], ty-layer['y'])/500)
                        candidates.append((score, tx, ty, tw, th))
        if candidates:
            _, layer['x'], layer['y'], layer['width'], layer['height'] = max(candidates)
        width, height = layer['width'], layer['height']
        # Inset the unrotated box so its rotated bounds stay in the chosen area.
        angle = abs(math.radians(layer['rotation']))
        cosine, sine = math.cos(angle), math.sin(angle)
        factor = min(1, width / (width*cosine + height*sine), height / (height*cosine + width*sine))
        inset_w, inset_h = max(1, int(width*factor)), max(1, int(height*factor))
        layer['x'] += (width-inset_w)//2
        layer['y'] += (height-inset_h)//2
        layer['width'], layer['height'] = inset_w, inset_h
        width, height = inset_w, inset_h
        # Reserve room for rotation and estimate the number of wrapped lines.
        angle = abs(math.radians(layer['rotation']))
        usable_w = max(1, width * math.cos(angle) - height * math.sin(angle)) * 0.92
        usable_h = max(1, height * math.cos(angle) - width * math.sin(angle)) * 0.9
        text = layer['text']
        def fits(size):
            chars = max(1, int(usable_w / (size * (0.62 if layer['font'] == 'mono' else 0.55))))
            lines = sum(max(1, math.ceil(len(line) / chars)) for line in text.splitlines())
            return lines * size * 1.25 <= usable_h
        low, high = 8, min(300, max(8, height))
        while low < high:
            mid = (low + high + 1) // 2
            if fits(mid): low = mid
            else: high = mid - 1
        layer['size'] = max(8, int(low * rng.uniform(0.88, 1.0)))
        occupied.append(dict(layer))
    return layers


def pixels(value):
    match = re.fullmatch(r'\s*(-?\d+(?:\.\d+)?)px\s*', str(value))
    if not match:
        raise ValueError('unsupported dimension')
    return float(match.group(1))


def text_layers(spec, width, height):
    layers = []
    for component in spec.get('components', []):
        if component.get('type') != 'TEXT' or not str(component.get('text', '')).strip():
            continue
        try:
            x, y = pixels(component['left']), pixels(component['top'])
            w, h = pixels(component['width']), pixels(component['height'])
            size = pixels(component['fontSize'])
            if w <= 0 or h <= 0 or size <= 0 or x >= width or y >= height or x+w <= 0 or y+h <= 0:
                continue
            transform = component.get('transform', 'none') or 'none'
            rotation = 0
            if transform != 'none':
                match = re.fullmatch(r'rotate\((-?\d+(?:\.\d+)?)deg\)', transform)
                if not match:
                    continue
                rotation = -float(match.group(1))
            ink = str(component.get('color', ''))
            rgb = re.fullmatch(r'rgb\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*\)', ink)
            if rgb and all(int(c) <= 255 for c in rgb.groups()):
                ink = '#%02X%02X%02X' % tuple(map(int, rgb.groups()))
            if not re.fullmatch(r'#[0-9a-fA-F]{6}', ink):
                ink = '#FFFFFF'
            family = str(component.get('fontFamily', ''))
            weight = str(component.get('fontWeight', '400'))
            style = str(component.get('fontStyle', 'normal'))
            font = 'italic' if style == 'italic' else 'bold' if weight.isdigit() and int(weight) >= 600 else 'regular'
            if 'mono' in family.lower():
                font = 'mono'
            spacing = 1.2
            try:
                spacing = max(1, min(3, pixels(component['lineHeight']) / size))
            except (KeyError, ValueError):
                pass
            scale = min(1080 / width, 1350 / height)
            layers.append({'id': f'text_{len(layers)+1}', 'text': str(component['text']),
                           'x': max(0, round(x / width * 1080)), 'y': max(0, round(y / height * 1350)),
                           'width': min(1080-max(0, round(x / width * 1080)), max(1, round(w / width * 1080))),
                           'height': min(1350-max(0, round(y / height * 1350)), max(1, round(h / height * 1350))),
                           'font': font, 'source_font': family, 'size': max(8, min(300, round(size * scale))),
                           'color': ink, 'align': component.get('textAlign') if component.get('textAlign') in ('left','center','right') else 'left',
                           'rotation': rotation, 'line_spacing': round(spacing, 3)})
        except (KeyError, TypeError, ValueError, OverflowError):
            continue
    return layers


def convert(spec, layout_id):
    width, height = pixels(spec['width']), pixels(spec['height'])
    if width <= 0 or height <= 0:
        return None
    slots = []
    for component in spec.get('components', []):
        if component.get('type') != 'IMAGE':
            continue
        try:
            x, y = pixels(component['left']), pixels(component['top'])
            w, h = pixels(component['width']), pixels(component['height'])
            if w <= 0 or h <= 0 or float(component.get('opacity', 1)) < 0.9:
                continue
            # Only use substantial images inside the canvas. Small icons and
            # off-canvas decorative layers are unsuitable as photo slots.
            if w * h < width * height * 0.06 or x < -1 or y < -1 or x+w > width+1 or y+h > height+1:
                continue
            transform = component.get('transform', 'none') or 'none'
            rotation = 0.0
            if transform != 'none':
                match = re.fullmatch(r'rotate\((-?\d+(?:\.\d+)?)deg\)', transform)
                if not match:
                    continue
                rotation = -float(match.group(1))  # CSS clockwise, Go counterclockwise
            slots.append({'id': f'photo_{len(slots)+1}', 'role': 'supporting',
                          'x': round(x / width * 1080), 'y': round(y / height * 1350),
                          'width': round(w / width * 1080), 'height': round(h / height * 1350),
                          'rotation': rotation})
        except (KeyError, TypeError, ValueError, OverflowError):
            continue
    if not 2 <= len(slots) <= 6:
        return None
    slots[max(range(len(slots)), key=lambda i: slots[i]['width'] * slots[i]['height'])]['role'] = 'hero'
    return {'id': f'lica_{layout_id}', 'name': f'LICA Composition {layout_id[:8]}',
            'category': 'lica', 'source': {'dataset': 'LICA', 'layout_id': layout_id},
            'canvas': {'width': 1080, 'height': 1350, 'background': '#EAE6DE'},
            'slots': slots, 'text_areas': [], 'text_layers': collage_text_areas(slots, layout_id)}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('layouts', type=Path)
    parser.add_argument('--root', type=Path, default=Path(__file__).resolve().parents[1])
    parser.add_argument('--per-count', type=int, default=8)
    parser.add_argument('--enrich-existing', action='store_true', help='Add text metadata to existing catalog templates')
    args = parser.parse_args()
    destination = args.root / 'templates' / 'lica'
    destination.mkdir(parents=True, exist_ok=True)
    catalog_path = args.root / 'templates' / 'templates.json'
    catalog = json.loads(catalog_path.read_text(encoding='utf-8'))
    if args.enrich_existing:
        sources = {p.stem: p for p in args.layouts.rglob('*.json')}
        updates = []
        for item in catalog['templates']:
            target = args.root / item['path']
            template = json.loads(target.read_text(encoding='utf-8'))
            source_id = template.get('source', {}).get('layout_id')
            if source_id not in sources:
                raise SystemExit(f'Missing LICA source for {item["id"]}; no templates changed')
            spec = json.loads(sources[source_id].read_text(encoding='utf-8'))
            template['text_layers'] = collage_text_areas(template['slots'], source_id)
            updates.append((target, template))
        for target, template in updates:
            target.write_text(json.dumps(template, indent=2) + '\n', encoding='utf-8')
        print(f'Updated typography for {len(updates)} layouts')
        return
    previous = [item for item in catalog['templates'] if item['id'].startswith('lica_')
                and item['path'] == f"templates/lica/{item['id']}.json"
                and re.fullmatch(r'lica_[A-Za-z0-9_-]+', item['id'])]
    catalog['templates'] = []
    seen = set()
    candidates = defaultdict(list)
    for path in sorted(args.layouts.rglob('*.json')):
        try:
            result = convert(json.loads(path.read_text(encoding='utf-8')), path.stem)
        except (OSError, ValueError, KeyError, TypeError):
            continue
        if not result:
            continue
        geometry = json.dumps(result['slots'], sort_keys=True)
        if geometry in seen:
            continue
        seen.add(geometry)
        candidates[len(result['slots'])].append(result)
    selected = []
    for count in range(2, 7):
        group = candidates[count]
        # Spread selections across the available layouts in each photo count.
        size = min(args.per_count, len(group))
        selected.extend(group[index * len(group) // size] for index in range(size))
    if not selected:
        raise SystemExit('No compatible LICA layouts found; catalog unchanged')
    for item in previous:
        old_file = destination / f"{item['id']}.json"
        if old_file.is_file():
            old_file.unlink()
    for result in selected:
        output = destination / f"{result['id']}.json"
        output.write_text(json.dumps(result, indent=2) + '\n', encoding='utf-8')
        catalog['templates'].append({'id': result['id'], 'name': result['name'],
                                    'path': f'templates/lica/{output.name}'})
    catalog_path.write_text(json.dumps(catalog, indent=2) + '\n', encoding='utf-8')
    print(f'Imported {len(selected)} LICA layouts')


if __name__ == '__main__':
    main()
