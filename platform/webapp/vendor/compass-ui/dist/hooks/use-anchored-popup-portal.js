import { useRef as O, useState as w, useCallback as H, useLayoutEffect as E } from "react";
import { createPortal as R } from "react-dom";
import { ANCHORED_POPUP_GAP as S, ANCHORED_POPUP_Z_INDEX as U, getAnchoredPopupContainerFrame as T, computeAnchoredPopupPlacement as k, computeAnchoredPopupFixedStyle as B } from "../utils/anchoredPopupPlacement.js";
const G = "below";
function A(n) {
  return typeof document > "u" ? null : n ?? document.body;
}
function V(n) {
  return n === document.body;
}
function q(n, u, C) {
  const {
    preferredHeight: l,
    maxHeightCap: p,
    contentRef: o,
    portalContainer: s = null,
    zIndex: a = U,
    matchWidth: c = !0,
    gap: m = S
  } = C, f = O(null), [y, z] = w(G), [F, L] = w(p ?? l), [_, D] = w({
    position: "fixed",
    top: 0,
    left: 0,
    width: c ? 0 : void 0,
    zIndex: a
  }), i = H(() => {
    var v, b;
    const e = n.current;
    if (!e) return;
    const t = A(s);
    if (!t) return;
    const h = e.getBoundingClientRect(), x = window.innerHeight, d = V(t) ? void 0 : T(t), g = ((v = o == null ? void 0 : o.current) == null ? void 0 : v.offsetHeight) ?? ((b = f.current) == null ? void 0 : b.offsetHeight) ?? 0, M = g > 0 ? g : l, { placement: P, maxHeight: N } = k(h, x, {
      gap: m,
      preferredHeight: M,
      maxHeightCap: p,
      bounds: d == null ? void 0 : d.bounds
    }), r = B(h, P, {
      gap: m,
      zIndex: a,
      width: c ? h.width : void 0,
      viewportHeight: x,
      containerFrame: d
    });
    z(P), L(N), D({
      position: r.position,
      left: r.left,
      zIndex: r.zIndex,
      ...c ? { width: r.width } : null,
      ...P === "below" ? { top: r.top, bottom: "auto" } : { bottom: r.bottom, top: "auto" }
    });
  }, [
    n,
    o,
    m,
    c,
    p,
    s,
    l,
    a
  ]);
  E(() => {
    if (!u) return;
    i();
    function e() {
      i();
    }
    return window.addEventListener("resize", e), document.addEventListener("scroll", e, !0), () => {
      window.removeEventListener("resize", e), document.removeEventListener("scroll", e, !0);
    };
  }, [u, i]), E(() => {
    if (!u) return;
    const e = (o == null ? void 0 : o.current) ?? f.current;
    if (!e || typeof ResizeObserver > "u") return;
    const t = new ResizeObserver(() => i());
    return t.observe(e), () => t.disconnect();
  }, [u, o, i]);
  const I = H(
    (e) => {
      const t = A(s);
      return t ? R(e, t) : null;
    },
    [s]
  );
  return {
    placement: y,
    maxHeight: F,
    style: _,
    portalRef: f,
    renderPortal: I
  };
}
export {
  q as useAnchoredPopupPortal
};
//# sourceMappingURL=use-anchored-popup-portal.js.map
