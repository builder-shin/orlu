import { useRef as m, useEffect as x } from "react";
const w = [
  "a[href]",
  "area[href]",
  "button:not([disabled])",
  'input:not([disabled]):not([type="hidden"])',
  "select:not([disabled])",
  "textarea:not([disabled])",
  "summary",
  '[contenteditable=""]',
  '[contenteditable="true"]',
  "[tabindex]"
].join(",");
function A(r, i) {
  for (let t = r; t; t = t.parentElement) {
    if (t.hidden || t.hasAttribute("inert") || t.getAttribute("aria-hidden") === "true") return !0;
    const d = getComputedStyle(t);
    if (d.display === "none" || t === r && d.visibility === "hidden") return !0;
    if (t === i) break;
  }
  return !1;
}
function S(r) {
  return Array.from(
    r.querySelectorAll(w)
  ).filter(
    (i) => i.tabIndex >= 0 && !i.matches(":disabled") && !A(i, r)
  );
}
const u = [];
function C(r, {
  initialFocusRef: i,
  closeOnEscape: t = !0,
  onClose: d,
  active: h = !0
}) {
  const y = m(i);
  y.current = i;
  const p = m({ closeOnEscape: t, onClose: d });
  p.current = { closeOnEscape: t, onClose: d };
  const v = m(null), l = m(
    null
  );
  x(() => {
    var o;
    const c = document.activeElement;
    function a() {
      const s = u[u.length - 1], f = v.current;
      return f && u.includes(f) ? s === f : l.current ? l.current.wasTop && s === l.current.below : s === void 0;
    }
    const e = r.current, n = (o = y.current) == null ? void 0 : o.current;
    return n && (e != null && e.contains(n)) && n.focus(), (!n || document.activeElement !== n) && (e == null || e.focus()), () => {
      a() && c && c.isConnected && typeof c.focus == "function" && c.focus();
    };
  }, [r]), x(() => {
    if (!h) return;
    const c = {};
    u.push(c), v.current = c, l.current = null;
    function a(e) {
      var g, k;
      if (e.defaultPrevented || u[u.length - 1] !== c)
        return;
      const n = r.current;
      if (!n) return;
      if (e.key === "Escape") {
        p.current.closeOnEscape && ((k = (g = p.current).onClose) == null || k.call(g));
        return;
      }
      if (e.key !== "Tab") return;
      const o = S(n);
      if (o.length === 0) {
        e.preventDefault(), n.focus();
        return;
      }
      const s = o[0], f = o[o.length - 1], b = document.activeElement, E = !n.contains(b);
      e.shiftKey ? (E || b === s || b === n) && (e.preventDefault(), f.focus()) : (E || b === f) && (e.preventDefault(), s.focus());
    }
    return document.addEventListener("keydown", a), () => {
      document.removeEventListener("keydown", a);
      const e = u.indexOf(c);
      l.current = {
        wasTop: e === u.length - 1,
        below: u[e - 1]
      }, u.splice(e, 1);
    };
  }, [r, h]);
}
export {
  C as useModalFocus
};
//# sourceMappingURL=use-modal-focus.js.map
