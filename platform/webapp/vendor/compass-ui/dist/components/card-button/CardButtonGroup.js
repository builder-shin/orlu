import { jsx as E } from "react/jsx-runtime";
import { useRef as v, useLayoutEffect as R } from "react";
import w from "./CardButtonGroup.module.scss.js";
function h(n) {
  return [...n.querySelectorAll('[role="radio"]')];
}
function m(n) {
  return h(n).filter((o) => !o.disabled);
}
function b(n, o) {
  const a = h(n);
  if (a.length === 0) return;
  const s = m(n), l = s.find((r) => r.getAttribute("aria-checked") === "true") ?? a.find((r) => r.getAttribute("aria-checked") === "true"), f = o && a.includes(o) && !o.disabled ? o : l ?? s[0] ?? a[0];
  a.forEach((r) => {
    r.tabIndex = r === f ? 0 : -1;
  });
}
function y({
  children: n,
  className: o = "",
  role: a = "radiogroup",
  onKeyDown: s,
  onFocus: l,
  ...f
}) {
  const r = v(null);
  R(() => {
    const e = r.current;
    e != null && b(e);
  }, [n]);
  const k = (e) => {
    l == null || l(e);
    const c = e.currentTarget;
    if (h(c).length === 0) return;
    const t = e.target;
    if (!(t instanceof HTMLElement)) return;
    const i = t.closest('[role="radio"]');
    i == null || !c.contains(i) || b(c, i);
  }, p = (e) => {
    if (s == null || s(e), e.defaultPrevented) return;
    const c = r.current;
    if (c == null) return;
    const t = m(c);
    if (t.length === 0) return;
    const i = document.activeElement;
    if (!(i instanceof HTMLElement) || !c.contains(i)) return;
    const A = i.closest('[role="radio"]'), g = t.findIndex((u) => u === A);
    if (g < 0) return;
    const d = (u) => {
      e.preventDefault(), b(c, u), u.focus({ focusVisible: !0 }), u.getAttribute("aria-checked") !== "true" && u.click();
    };
    switch (e.key) {
      case "ArrowRight":
      case "ArrowDown":
        d(t[(g + 1) % t.length]);
        break;
      case "ArrowLeft":
      case "ArrowUp":
        d(t[(g - 1 + t.length) % t.length]);
        break;
      case "Home":
        d(t[0]);
        break;
      case "End":
        d(t[t.length - 1]);
        break;
    }
  };
  return /* @__PURE__ */ E(
    "div",
    {
      role: a,
      className: [w["card-button-group"], o].filter(Boolean).join(" "),
      ...f,
      ref: r,
      onKeyDown: p,
      onFocus: k,
      children: n
    }
  );
}
export {
  y as default
};
//# sourceMappingURL=CardButtonGroup.js.map
