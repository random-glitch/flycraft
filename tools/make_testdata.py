#!/usr/bin/env python3
"""Make small made-up brains plus reference answers for brain/brain_test.go.

Python only because the reference model it imports (fly-brain-fpga/sim/fixed_point_model.py) is Python.
Random wiring, no FlyWire data, so the output is safe to commit.

  cd ~/fly-brain-fpga && .venv/bin/python ~/flycraft/tools/make_testdata.py
"""
import json, sys
from pathlib import Path
import numpy as np

FPGA = Path.home() / "fly-brain-fpga"
sys.path.insert(0, str(FPGA))
from sim.fixed_point_model import FixedPointBrainCPU, counter_rng_u24_numpy, rate_hz_to_prob_u24  # noqa: E402
from tools.pack_brain import pack_csr_to_ddr_beats, pack_stim_groups  # noqa: E402
from tools.phase4_pack import (  # noqa: E402
    hash_from_trace, pack_dan, pack_pmeta, pack_pptr, pack_pw0, plastic_update_punish)

OUT = Path(__file__).resolve().parents[1] / "brain" / "testdata"
K_DEP, LAM = 4971 * 40, 655  # bigger learning step than the card's, so a small brain visibly learns


def build(name, n, deg, wmax, rng, hot):
    """Neurons 0-99 act as memory cells, 500-519 as the output cells they learn onto, 520-531 as punishment cells."""
    rows = []
    for i in range(n):
        k = int(rng.integers(0, 2 * deg))
        t = np.sort(rng.choice(n, k, replace=False))
        if i < 100:
            t = t[(t < 500) | (t >= 520)]
        w = rng.integers(1, wmax + 1, len(t))
        if (rng.random() < (0.5 if hot else 0.25)):
            w = -w
        rows.append((t, w))
    edges, prows = [], []
    for kc in range(100):
        t = np.sort(rng.choice(np.arange(500, 520), 6, replace=False))
        w = rng.integers(5, 60, 6) * (-1 if kc % 9 == 0 else 1)
        prows.append((t, w))
        for d, x in zip(t, w):
            edges.append(dict(kc=kc, dst=int(d), is_appr=bool(d < 512), sign_neg=bool(x < 0), w0_q=int(abs(x)) << 8))
    perm = rng.permutation(len(edges))
    for i, e in enumerate(edges):
        e["kc_shuf"] = edges[perm[i]]["kc"]

    def csr(extra):
        ptr, idx, ws, off = [0], [], [], []
        for i, (t, w) in enumerate(rows):
            idx += list(t); ws += list(w)
            if extra and i < 100:
                off += range(len(idx), len(idx) + 6)
                idx += list(prows[i][0]); ws += list(prows[i][1])
            ptr.append(len(idx))
        return np.array(ptr), np.array(idx, np.int32), np.array(ws, np.int32), np.array(off)

    grp = np.zeros(n, np.uint8)
    grp[0:60], grp[60:100], grp[200:230], grp[520:532] = 1, 2, 7, 4
    pptr = np.array([(6 << 15) | (i * 6) if i < 100 else 0 for i in range(n)], np.uint32)
    dans = list(range(520, 532))
    d = OUT / name
    d.mkdir(parents=True, exist_ok=True)
    sp, si, sw, _ = csr(False)
    cp, ddr = pack_csr_to_ddr_beats(n, sp, si, sw)
    for f, a in dict(csr_ptr=cp, ddr_edges=ddr, stim_rows=pack_stim_groups(n, grp), pptr=pack_pptr(pptr),
                     pmeta=pack_pmeta(edges), pw0=pack_pw0(edges), dan=pack_dan(dans)).items():
        (d / f"{f}.bin").write_bytes(a.tobytes())

    fp, fi, fw, off = csr(True)
    brain = FixedPointBrainCPU(n, fp, fi, fw)
    sign = np.array([-1 if e["sign_neg"] else 1 for e in edges], np.int64)
    w0 = np.array([e["w0_q"] for e in edges], np.int32)
    w, trials = w0.copy(), []
    # groups Hz, learn?, lesion, shuffle, reset weights first
    plan = [({1: 80}, 0, 0, 0, 0), ({1: 80, 4: 100}, 1, 0, 0, 0), ({1: 80, 4: 100}, 1, 0, 0, 0), ({1: 80}, 0, 0, 0, 0),
            ({2: 200, 7: 150}, 0, 0, 0, 0), ({2: 120, 4: 100}, 1, 1, 0, 0), ({1: 80, 4: 100}, 1, 0, 1, 1), ({}, 0, 0, 0, 0)]
    for k, (hz, learn, lesion, shuf, rst) in enumerate(plan):
        if rst:
            w = w0.copy()
        brain.set_plastic_weights(off, w.astype(np.int64) * sign)
        rate = {g: rate_hz_to_prob_u24(h) for g, h in hz.items()}
        idx = np.flatnonzero(np.isin(grp, list(rate)))
        c, ovf, tr = brain.run_trial(idx, np.array([rate[grp[i]] for i in idx], np.uint32), seed=11 + k,
                                     n_steps=1000, record_spikes=True)
        if learn:
            w = plastic_update_punish(edges, w, c.astype(np.int64), dans, "all" if lesion else "none", K_DEP, LAM, bool(shuf))
        trials.append(dict(seed=11 + k, steps=1000, prob={str(g): p for g, p in rate.items()}, reset_weights=bool(rst),
                           spikes=ovf.total_spikes, hash=f"0x{hash_from_trace(tr):016x}", g_sat=ovf.g_add_sat,
                           v_sat=ovf.v_update_sat, counts=c.tolist(), learn=bool(learn), lesion=bool(lesion),
                           shuffle=bool(shuf), weights_after=w.tolist()))
    print(name, [(t["spikes"], t["g_sat"], t["v_sat"], sum(a != b for a, b in zip(t["weights_after"], w0.tolist()))) for t in trials])
    (d / "answers.json").write_text(json.dumps(dict(n=n, k_dep=K_DEP, lam=LAM, trials=trials), separators=(",", ":")) + "\n")


build("small", 601, 12, 30, np.random.default_rng(1), False)
build("hot", 601, 40, 4000, np.random.default_rng(2), True)
ids = np.array([0, 1, 15, 16, 600, 138638], np.uint32)
(OUT / "rng.json").write_text(json.dumps([dict(seed=s, step=t, id=int(i), want=int(v)) for s in (0, 7, 2**32 - 1)
    for t in (0, 1, 2999, 50000, 2**31) for i, v in zip(ids, counter_rng_u24_numpy(s, t, ids))], separators=(",", ":")) + "\n")
