"""Turn AI-generated character sheets into game sprites (Python 3, stdlib only).

Source sheets (PNG, flat magenta background, strict grid) go to build/ai-cast/<sheet>.png.
Usage from the repo root:
    python3 tools/art/ai_cast.py <job>...      jobs: baristas, npcs, patrons, board, icon

Each job crops one cell per character, keys out the background, keeps the largest
connected shapes (dropping slivers of neighbouring cells), scales to 96x120 by
majority vote and quantises to the first 15 palette colours of config/ui.json.
"""
from pathlib import Path
from collections import Counter
import json, struct, sys, zlib

ROOT = Path(__file__).resolve().parents[2]
SRC = ROOT / 'build/ai-cast'
OUT = ROOT / 'assets_src'
SHOTS = ROOT / 'build/shots'
W, H = 96, 120
PAL = [tuple(bytes.fromhex(c[1:])) for c in json.loads((ROOT / 'config/ui.json').read_text())['palette'][:15]]

# job name: (sheet, cols, rows, index, flip). Baristas and visitors face the player.
JOBS = {
    'shiba': ('bar1', 3, 2, 0, False), 'dachs_long': ('bar1', 3, 2, 1, False), 'dachs_short': ('bar1', 3, 2, 2, False),
    'golden': ('bar1', 3, 2, 3, False), 'teddy': ('bar1', 3, 2, 4, False), 'corgi': ('bar1', 3, 2, 5, False),
    'bichon': ('bar2', 2, 1, 0, False), 'tianyuan': ('bar2', 2, 1, 1, False),
    'laowang': ('laowang_police', 2, 1, 0, False), 'police': ('laowang_police', 2, 1, 1, False),
    'mole_bean': ('npcs', 3, 2, 0, False), 'fox_hunter': ('npcs', 3, 2, 1, False),
    'owl_accountant': ('npcs', 3, 2, 2, False), 'union_rep': ('npcs', 3, 2, 3, False),
    'blogger': ('npcs', 3, 2, 4, False), 'critic': ('npcs', 3, 2, 5, False),
}
NPCS = {'laowang', 'police', 'mole_bean', 'fox_hunter', 'owl_accountant', 'union_rep', 'blogger', 'critic'}
PATRON_SHEETS = {1: ('patrons1', 3, 2), 2: ('patrons2', 3, 2), 3: ('patrons3', 3, 2), 4: ('patrons4', 2, 1)}


def decode(path):
    d = Path(path).read_bytes()
    assert d[:8] == b'\x89PNG\r\n\x1a\n', 'not a PNG'
    pos, idat, plte = 8, b'', b''
    while pos < len(d):
        n = struct.unpack('>I', d[pos:pos + 4])[0]
        k, b = d[pos + 4:pos + 8], d[pos + 8:pos + 8 + n]
        pos += 12 + n
        if k == b'IHDR':
            w, h, bd, ct, _, _, il = struct.unpack('>IIBBBBB', b)
        elif k == b'PLTE':
            plte = b
        elif k == b'IDAT':
            idat += b
    assert bd == 8 and il == 0 and ct in (2, 6, 3), (bd, ct, il)
    ch = {2: 3, 6: 4, 3: 1}[ct]
    raw, stride, out, prev, p = zlib.decompress(idat), w * ch, [], bytearray(w * ch), 0
    for _ in range(h):
        f, line, p = raw[p], bytearray(raw[p + 1:p + 1 + stride]), p + 1 + stride
        for i in range(stride):
            a = line[i - ch] if i >= ch else 0
            bq = prev[i]
            c = prev[i - ch] if i >= ch else 0
            v = line[i]
            if f == 1:
                v += a
            elif f == 2:
                v += bq
            elif f == 3:
                v += (a + bq) >> 1
            elif f == 4:
                pa, pb, pc = abs(bq - c), abs(a - c), abs(a + bq - 2 * c)
                v += a if pa <= pb and pa <= pc else (bq if pb <= pc else c)
            line[i] = v & 255
        out.append(line)
        prev = line
    px = []
    for line in out:
        row = []
        for x in range(w):
            q = line[x * ch:x * ch + ch]
            row.append(tuple(plte[q[0] * 3:q[0] * 3 + 3]) if ct == 3 else tuple(q[:3]))
        px.append(row)
    return px


def key_magenta(px):
    h, w = len(px), len(px[0])
    base = Counter(px[0][:8] + px[0][-8:]).most_common(1)[0][0]

    def near(c):
        r, g, b = c
        return sum((a - b) ** 2 for a, b in zip(c, base)) < 60 * 60 or (r - g > 70 and b - g > 45)  # true magenta only: pink cheeks stay
    bg = [[False] * w for _ in range(h)]
    stack = [(x, y) for x in range(w) for y in (0, h - 1) if near(px[y][x])] + [(x, y) for y in range(h) for x in (0, w - 1) if near(px[y][x])]
    while stack:
        x, y = stack.pop()
        if bg[y][x]:
            continue
        bg[y][x] = True
        for nx, ny in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
            if 0 <= nx < w and 0 <= ny < h and near(px[ny][nx]):
                stack.append((nx, ny))
    return bg


_cache = {}


def load(name):
    if name not in _cache:
        px = decode(SRC / f'{name}.png')
        _cache[name] = (px, key_magenta(px))
    return _cache[name]


def cut(name, cols, rows, index, pad=6):
    px, bg = load(name)
    h, w = len(px), len(px[0])
    ox, oy = int(index % cols * w / cols), int(index // cols * h / rows)
    region = {(x, y) for y in range(max(0, oy - pad), min(h, int(oy + h / rows) + pad))
              for x in range(max(0, ox - pad), min(w, int(ox + w / cols) + pad)) if not bg[y][x]}
    comps, seen = [], set()
    for start in sorted(region):
        if start in seen:
            continue
        stack, comp = [start], []
        seen.add(start)
        while stack:
            x, y = stack.pop()
            comp.append((x, y))
            for nb in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                if nb in region and nb not in seen:
                    seen.add(nb)
                    stack.append(nb)
        comps.append(comp)
    if not comps:
        raise SystemExit(f'{name} cell {index}: empty after keying')
    big = max(len(c) for c in comps)
    keep = [p for c in comps if len(c) >= big * 0.06 for p in c]
    xs, ys = [p[0] for p in keep], [p[1] for p in keep]
    return px, bg, (min(xs), min(ys), max(xs) + 1, max(ys) + 1), region - set(keep)


def nearest(c):
    r, g, b = c
    if g > r + 12 and g > b + 8:  # keep greens green: the warm palette would turn them brown
        return 10 if g < 110 else 9  # dark mint / mint
    return min(range(len(PAL)), key=lambda i: sum((a - b) ** 2 * q for a, b, q in zip(c, PAL[i], (2, 4, 3))))


def quantise(px, bg, box, dropped):
    x0, y0, x1, y1 = box
    sw, sh = x1 - x0, y1 - y0
    k = min(W / sw, H / sh)
    dw, dh = max(1, round(sw * k)), max(1, round(sh * k))
    grid = [[0] * dw for _ in range(dh)]
    for ty in range(dh):
        for tx in range(dw):
            votes = Counter()
            for sy in range(y0 + ty * sh // dh, max(y0 + ty * sh // dh + 1, y0 + (ty + 1) * sh // dh)):
                for sx in range(x0 + tx * sw // dw, max(x0 + tx * sw // dw + 1, x0 + (tx + 1) * sw // dw)):
                    if not bg[sy][sx] and (sx, sy) not in dropped:
                        votes[nearest(px[sy][sx])] += 1
            if votes:
                grid[ty][tx] = votes.most_common(1)[0][0] + 1
    return grid


def place(grid, anchor):
    out = [[0] * W for _ in range(H)]
    dh, dw = len(grid), len(grid[0])
    dx, dy = (W - dw) // 2, 0 if anchor == 'top' else H - dh
    for y in range(dh):
        for x in range(dw):
            if grid[y][x] and 0 <= y + dy < H:
                out[y + dy][x + dx] = grid[y][x]
    return out


def shift(grid, dy):
    blank = [0] * W
    if dy >= 0:
        return [blank[:] for _ in range(min(H, dy))] + grid[:H - dy]
    return grid[-dy:] + [blank[:] for _ in range(-dy)]


def save(grid, path, scale=1):
    colours = [b'\0\0\0\0'] + [bytes(c) + b'\xff' for c in PAL]

    def chunk(k, b):
        return struct.pack('>I', len(b)) + k + b + struct.pack('>I', zlib.crc32(k + b))
    raw = b''.join((b'\0' + b''.join(colours[c] * scale for c in r)) * scale for r in grid)
    w, h = len(grid[0]) * scale, len(grid) * scale
    head = struct.pack('>IIBBBBB', w, h, 8, 6, 0, 0, 0)
    Path(path).write_bytes(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', head) + chunk(b'IDAT', zlib.compress(raw, 9)) + chunk(b'IEND', b''))


def sheet(name, frames):
    s = [[0] * (W * len(frames)) for _ in range(H)]
    for i, fr in enumerate(frames):
        for y, r in enumerate(fr):
            s[y][i * W:i * W + W] = r
    save(s, OUT / f'{name}.png')


def frame(name, i, fw=W, fh=H):
    px = decode(OUT / f'{name}.png')
    return [[nearest(px[y][x]) + 1 if px[y][x] != (0, 0, 0) else 0 for x in range(i * fw, (i + 1) * fw)] for y in range(fh)]


def downscale(grid, box, ow, oh):
    """Majority-vote downscale of grid[box] (used for the 16x16 staff avatar)."""
    x0, y0, x1, y1 = box
    out = [[0] * ow for _ in range(oh)]
    for ty in range(oh):
        for tx in range(ow):
            votes = Counter(grid[y][x] for y in range(y0 + (y1 - y0) * ty // oh, max(y0 + (y1 - y0) * ty // oh + 1, y0 + (y1 - y0) * (ty + 1) // oh))
                            for x in range(x0 + (x1 - x0) * tx // ow, max(x0 + (x1 - x0) * tx // ow + 1, x0 + (x1 - x0) * (tx + 1) // ow)) if grid[y][x])
            if votes:
                out[ty][tx] = votes.most_common(1)[0][0]
    return out


def avatar(g):
    """16x16 staff-list avatar: the head of a front-facing bust (top ~45 percent)."""
    return downscale(g, (24, 0, 72, 52), 16, 16)


def run(job):
    if job == 'patrons':
        for n in range(1, 21):
            name, cols, rows = PATRON_SHEETS[(n - 1) // 6 + 1]
            px, bg, box, dropped = cut(name, cols, rows, (n - 1) % 6)
            g = place(quantise(px, bg, box, dropped), 'top')
            sheet(f'patron_{n:02d}', [g, shift(g, 1)])
        return
    if job == 'board':
        dogs = ['shiba', 'dachs_long', 'dachs_short', 'golden', 'teddy', 'corgi', 'bichon', 'tianyuan']
        npcs = ['laowang', 'police', 'mole_bean', 'fox_hunter', 'owl_accountant', 'union_rep', 'blogger', 'critic']
        for groups, path in (([[frame('dog_' + d, 0) for d in dogs], [frame('npc_' + n, 0) for n in npcs]], 'cast-lineup.png'),
                             ([[frame(f'patron_{n:02d}', 0) for n in range(1, 11)], [frame(f'patron_{n:02d}', 0) for n in range(11, 21)]], 'patron-lineup.png')):
            board(groups, SHOTS / path)
        return
    if job == 'icon':
        icon()
        return
    name, cols, rows, idx, flip = JOBS[job]
    px, bg, box, dropped = cut(name, cols, rows, idx)
    g = place(quantise(px, bg, box, dropped), 'bottom')
    if flip:
        g = [r[::-1] for r in g]
    prefix = 'npc_' if job in NPCS else 'dog_'
    sheet(prefix + job, [g, shift(g, 1), shift(g, -1), g])
    if prefix == 'dog_':
        save(avatar(g), OUT / f'dog_{job}_icon.png')
    print(job, box)


def board(groups, path, scale=3):
    cells = [g for group in groups for g in group]
    cols, rows = max(len(g) for g in groups), len(groups)
    cw, ch, gap = W * scale + 8, H * scale + 8, 8
    s = [[1] * (cols * (cw + gap) + gap) for _ in range(rows * (ch + gap) + gap)]
    for k, g in enumerate(cells):
        gx, gy = gap + (k % cols) * (cw + gap) + 4, gap + (k // cols) * (ch + gap) + 4
        for y in range(H):
            for x in range(W):
                if g[y][x]:
                    for dy in range(scale):
                        s[gy + y * scale + dy][gx + x * scale:gx + x * scale + scale] = [g[y][x]] * scale
    SHOTS.mkdir(parents=True, exist_ok=True)
    save(s, path)


def icon():
    """Windows icon source (64x64 grid, x16): the shiba barista on a warm rounded tile."""
    tile = [[0] * 64 for _ in range(64)]
    for y in range(64):
        for x in range(64):
            if not ((x < 6 and y < 6 and x + y < 9) or (x > 57 and y < 6 and 63 - x + y < 9) or (x < 6 and y > 57 and x + 63 - y < 9) or (x > 57 and y > 57 and 63 - x + 63 - y < 9)):
                tile[y][x] = 6
    filled = lambda x, y: 0 <= x < 64 and 0 <= y < 64 and tile[y][x]
    rim = [[y, x] for y in range(64) for x in range(64) if tile[y][x] and any(not filled(x + dx, y + dy) for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)))]
    for y, x in rim:
        tile[y][x] = 1
        for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            if filled(x + dx, y + dy) and tile[y + dy][x + dx] == 6:
                tile[y + dy][x + dx] = 5
    sh = frame('dog_shiba', 0)
    for y in range(60):
        for x in range(48):
            votes = Counter(sh[y * 2 + v][x * 2 + u] for v in range(2) for u in range(2) if sh[y * 2 + v][x * 2 + u])
            if votes:
                tile[3 + y][8 + x] = votes.most_common(1)[0][0]
    save(tile, ROOT / 'icon/wwgame.png', 16)


if __name__ == '__main__':
    for j in sys.argv[1:]:
        run(j)
