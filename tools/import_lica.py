"""Convert LICA layout JSON files from a local dataset checkout into TVILY templates.

Usage: python tools/import_lica.py PATH_TO_LAYOUTS
LICA data is licensed CC BY 4.0. See templates/lica/ATTRIBUTION.md.
"""
import argparse
import json
import re
from collections import defaultdict
from pathlib import Path


def pixels(value):
    match = re.fullmatch(r'\s*(-?\d+(?:\.\d+)?)px\s*', str(value))
    if not match:
        raise ValueError('unsupported dimension')
    return float(match.group(1))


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
            'slots': slots, 'text_areas': []}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('layouts', type=Path)
    parser.add_argument('--root', type=Path, default=Path(__file__).resolve().parents[1])
    parser.add_argument('--per-count', type=int, default=8)
    args = parser.parse_args()
    destination = args.root / 'templates' / 'lica'
    destination.mkdir(parents=True, exist_ok=True)
    catalog_path = args.root / 'templates' / 'templates.json'
    catalog = json.loads(catalog_path.read_text(encoding='utf-8'))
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
