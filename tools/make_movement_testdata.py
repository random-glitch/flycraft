"""Reference player movement (Minecraft 1.21.1 rules) and the recorded answers for body/movement_test.go."""
import json, math, pathlib

W, H, STEP, EPS = 0.3, 1.8, 0.6, 1e-7
KINDS = {  # boxes, friction, water surface height
    "stone": ([(0, 0, 0, 1, 1, 1)], 0.6, 0), "ice": ([(0, 0, 0, 1, 1, 1)], 0.98, 0),
    "slab": ([(0, 0, 0, 1, .5, 1)], 0.6, 0), "water": ([], 0.6, 8 / 9),
    "fence": ([(.375, 0, .375, .625, 1.5, .625)], 0.6, 0),
    "stairs": ([(0, 0, 0, 1, .5, 1), (0, .5, .5, 1, 1, 1)], 0.6, 0),
}

class Sim:
    def __init__(s, world, pos):
        s.w, s.p, s.v = world, list(pos), [0.0, 0.0, 0.0]
        s.ground = s.hcol = False
        s.delay = 0
    def box(s, p=None):
        x, y, z = p or s.p
        return [x - W, y, z - W, x + W, y + H, z + W]
    def solids(s, b):
        out = []
        for x in range(math.floor(b[0]) - 1, math.floor(b[3]) + 2):
            for y in range(math.floor(b[1]) - 2, math.floor(b[4]) + 2):
                for z in range(math.floor(b[2]) - 1, math.floor(b[5]) + 2):
                    for k in KINDS.get(s.w.get((x, y, z)), ([], 0, 0))[0]:
                        out.append([k[0] + x, k[1] + y, k[2] + z, k[3] + x, k[4] + y, k[5] + z])
        return out
    @staticmethod
    def grow(b, m):
        return [b[i] + min(m[i], 0) for i in range(3)] + [b[i + 3] + max(m[i], 0) for i in range(3)]
    @staticmethod
    def sweep(b, m, solids):
        b, out = b[:], [0.0, 0.0, 0.0]
        for a in ([1, 2, 0] if abs(m[0]) < abs(m[2]) else [1, 0, 2]):
            d = m[a]
            o = [i for i in range(3) if i != a]
            for k in solids:
                if abs(d) < EPS:
                    d = 0.0
                    break
                if any(b[i + 3] - EPS <= k[i] or b[i] + EPS >= k[i + 3] for i in o):
                    continue
                if d > 0 and k[a] - b[a + 3] >= -EPS:
                    d = min(d, k[a] - b[a + 3])
                elif d < 0 and k[a + 3] - b[a] <= EPS:
                    d = max(d, k[a + 3] - b[a])
            if abs(d) < EPS:
                d = 0.0
            out[a] = d
            b[a] += d
            b[a + 3] += d
        return out
    def collide(s, m):
        b = s.box()
        got = s.sweep(b, m, s.solids(s.grow(b, m)))
        landed = got[1] != m[1] and m[1] < 0
        if (landed or s.ground) and (got[0] != m[0] or got[2] != m[2]):
            base = b[:]
            if landed:
                base[1] += got[1]; base[4] += got[1]
            near = s.grow(base, [m[0], STEP, m[2]])
            if not landed:
                near[1] -= 1e-5
            solids = s.solids(near)
            touching = [k for k in solids if all(near[i + 3] > k[i] and near[i] < k[i + 3] for i in range(3))]
            for f in sorted({e - base[1] for k in touching for e in (k[1], k[4])}):
                if f < 0 or f == got[1]:
                    continue
                if f > STEP:
                    break
                up = s.sweep(base, [m[0], f, m[2]], solids)
                if up[0] ** 2 + up[2] ** 2 > got[0] ** 2 + got[2] ** 2:
                    return [up[0], up[1] + base[1] - b[1], up[2]]
        return got
    def move(s):
        m = s.v[:]
        got = s.collide(m)
        if sum(c * c for c in got) > 1e-7:
            s.p = [s.p[i] + got[i] for i in range(3)]
        cx, cz = abs(got[0] - m[0]) >= 1e-5, abs(got[2] - m[2]) >= 1e-5
        s.hcol = cx or cz
        s.ground = got[1] != m[1] and m[1] < 0
        if cx: s.v[0] = 0.0
        if cz: s.v[2] = 0.0
        if got[1] != m[1]: s.v[1] = 0.0
    def depth(s, b):
        """How far water reaches above the bottom of box b, 0 if dry."""
        b = [b[0] + .001, b[1] + .001, b[2] + .001, b[3] - .001, b[4] - .001, b[5] - .001]
        d = 0.0
        for x in range(math.floor(b[0]), math.ceil(b[3])):
            for y in range(math.floor(b[1]), math.ceil(b[4])):
                for z in range(math.floor(b[2]), math.ceil(b[5])):
                    h = KINDS.get(s.w.get((x, y, z)), ([], 0, 0))[2]
                    if h and KINDS.get(s.w.get((x, y + 1, z)), ([], 0, 0))[2]: h = 1
                    if h and y + h >= b[1]: d = max(d, y + h - b[1])
        return d
    def push(s, fwd, left, speed, yaw):
        n = fwd * fwd + left * left
        if n < 1e-7: return
        if n > 1: fwd, left = fwd / math.sqrt(n), left / math.sqrt(n)
        sn, cs = math.sin(math.radians(yaw)), math.cos(math.radians(yaw))
        s.v[0] += (left * cs - fwd * sn) * speed
        s.v[2] += (fwd * cs + left * sn) * speed
    def tick(s, fwd=0, left=0, jump=False, sprint=False, yaw=0):
        if s.delay > 0: s.delay -= 1
        s.v = [0.0 if abs(c) < 0.003 else c for c in s.v]
        depth = s.depth(s.box())
        if jump:
            if depth > 0 and not (s.ground and depth <= 0.4):
                s.v[1] += 0.04 if depth > 0.4 or s.delay else 0
                if depth <= 0.4 and not s.delay: s.leap(sprint, yaw)
            elif s.ground and s.delay == 0:
                s.leap(sprint, yaw)
        else:
            s.delay = 0
        fwd, left = fwd * 0.98, left * 0.98
        if depth > 0:
            y0 = s.p[1]
            drag = 0.9 if sprint else 0.8
            s.push(fwd, left, 0.02, yaw)
            s.move()
            s.v = [s.v[0] * drag, s.v[1] * 0.8, s.v[2] * drag]
            if not sprint: s.v[1] -= 0.005
            if s.hcol:
                b = s.box([s.p[0] + s.v[0], y0 + s.v[1] + 0.6, s.p[2] + s.v[2]])
                hit = any(all(b[i + 3] > k[i] + EPS and b[i] < k[i + 3] - EPS for i in range(3)) for k in s.solids(b))
                if not hit and s.depth(b) == 0: s.v[1] = 0.3
            return
        below = s.w.get((math.floor(s.p[0]), math.floor(s.p[1] - 0.500001), math.floor(s.p[2])))
        slip = KINDS[below][1] if below else 0.6
        if s.ground:
            speed, drag = (0.13 if sprint else 0.1) * 0.216 / slip ** 3, slip * 0.91
        else:
            speed, drag = 0.026 if sprint else 0.02, 0.91
        s.push(fwd, left, speed, yaw)
        s.move()
        s.v = [s.v[0] * drag, (s.v[1] - 0.08) * 0.98, s.v[2] * drag]
    def leap(s, sprint, yaw):
        s.v[1] = max(0.42, s.v[1])
        if sprint:
            s.v[0] -= math.sin(math.radians(yaw)) * 0.2
            s.v[2] += math.cos(math.radians(yaw)) * 0.2
        s.delay = 10

def floor(kind="stone", r=40):
    return {(x, 0, z): kind for x in range(-6, 7) for z in range(-6, r)}
def put(w, *blocks):
    for x, y, z, k in blocks: w[(x, y, z)] = k
    return w
wall = lambda z, y, k: [(x, y, z, k) for x in range(-6, 7)]
F = dict(fwd=1)
CASES = {
    "walk": (floor(), (0, 1, 0), [(60, F)]),
    "sprint": (floor(), (0, 1, 0), [(60, dict(fwd=1, sprint=True))]),
    "sprint_jump": (floor(), (0, 1, 0), [(70, dict(fwd=1, sprint=True, jump=True))]),
    "jump": (floor(), (0, 1, 0), [(3, {}), (1, dict(jump=True)), (20, {})]),
    "strafe_turn": (floor(), (0, 1, 8), [(20, dict(fwd=1, left=1, yaw=30)), (20, dict(fwd=-1, yaw=135)), (10, {})]),
    "ice_slide": (floor("ice"), (0, 1, 0), [(25, F), (30, {})]),
    "fall": (floor(), (0, 21, 0), [(60, {})]),
    "wall": (put(floor(), *wall(4, 1, "stone"), *wall(4, 2, "stone")), (0, 1, 0), [(40, dict(fwd=1, yaw=-25))]),
    "head_bump": (put(floor(), *[b for z in range(-6, 12) for b in wall(z, 3, "stone")]), (0, 1, 0), [(40, dict(fwd=1, jump=True))]),
    "slab_step": (put(floor(), *wall(4, 1, "slab"), *wall(5, 1, "stone")), (0, 1, 0), [(50, F)]),
    "stairs": (put(floor(), *wall(4, 1, "stairs"), *wall(5, 1, "stone"), *wall(5, 2, "stairs")), (0, 1, 0), [(50, F)]),
    "jump_block": (put(floor(), *wall(4, 1, "stone")), (0, 1, 0), [(50, dict(fwd=1, jump=True))]),
    "fence_blocks_jump": (put(floor(), *wall(4, 1, "fence")), (0.5, 1, 0), [(60, dict(fwd=1, jump=True))]),
    "ledge": ({k: v for k, v in floor().items() if k[2] < 4}, (0, 1, 0), [(40, F)]),
    "swim_out": (put(floor(), *[b for z in range(-5, 6) for y in (1, 2, 3) for b in wall(z, y, "water")],
                     *[b for y in (1, 2, 3) for b in wall(6, y, "stone")]), (0, 2, 2), [(20, {}), (140, dict(fwd=1, jump=True))]),
}
out = {"kinds": {k: dict(boxes=[list(b) for b in v[0]], friction=v[1], water=v[2]) for k, v in KINDS.items()}, "cases": {}}
ref = {}
for name, (w, pos, script) in CASES.items():
    s, path, inputs = Sim(w, pos), [], []
    for n, kw in script:
        inputs.append(dict(ticks=n, fwd=kw.get("fwd", 0), left=kw.get("left", 0), jump=kw.get("jump", False), sprint=kw.get("sprint", False), yaw=kw.get("yaw", 0)))
        for _ in range(n):
            s.tick(**kw)
            path.append([*s.p, *s.v, int(s.ground)])
    ref[name] = path
    out["cases"][name] = dict(start=pos, blocks=[[*k, v] for k, v in sorted(w.items())], inputs=inputs, path=path)
speed = lambda p: (p[-1][2] - p[-21][2])
print("walk m/s", speed(ref["walk"]), "sprint", speed(ref["sprint"]), "sprint-jump", (ref["sprint_jump"][-1][2]-ref["sprint_jump"][-37][2])/36*20,
      "jump apex", max(p[1] for p in ref["jump"]) - 1, "fall ticks", next(i for i, p in enumerate(ref["fall"]) if p[6]) + 1)
for n, p in ref.items(): print(f"{n:18}", [round(c, 3) for c in p[-1]], "maxy", round(max(q[1] for q in p), 3))
pathlib.Path("body/testdata/movement.json").write_text(json.dumps(out, separators=(",", ":")))
