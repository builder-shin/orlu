import { Children as h, isValidElement as g, cloneElement as C } from "react";
import { mergeClassNames as m } from "./props.js";
function N(e, t) {
  typeof e == "function" ? e(t) : e != null && (e.current = t);
}
function R(...e) {
  return (t) => {
    for (const n of e)
      N(n, t);
  };
}
function v(e) {
  var n;
  const t = (n = e.props) == null ? void 0 : n.ref;
  return t !== void 0 ? t : e.ref;
}
function E(e) {
  var t;
  return e.length > 2 && e.startsWith("on") && e[2] === ((t = e[2]) == null ? void 0 : t.toUpperCase());
}
function b(e, t) {
  const n = { ...t };
  for (const r of Object.keys(e)) {
    const o = e[r], l = t[r];
    E(r) ? typeof o == "function" && typeof l == "function" ? n[r] = (...c) => {
      const s = c[0];
      l(...c), s != null && s.defaultPrevented || o(...c);
    } : typeof o == "function" && (n[r] = o) : r === "style" ? n.style = {
      ...typeof o == "object" && o != null ? o : null,
      ...typeof l == "object" && l != null ? l : null
    } : r === "className" ? n.className = m(
      typeof o == "string" ? o : void 0,
      typeof l == "string" ? l : void 0
    ) : r in t || (n[r] = o);
  }
  return n;
}
function y(e) {
  return e == null || e === !1 || e === !0 ? !1 : typeof e == "string" ? e.length > 0 : Array.isArray(e) ? e.some(y) : !0;
}
function p(e) {
  e.preventDefault(), e.stopPropagation();
}
function V({
  child: e,
  props: t,
  ref: n,
  content: r,
  disabled: o = !1,
  disabledClassName: l,
  warnOnChildContent: c = !1
}) {
  const s = process.env.NODE_ENV !== "production";
  let i = null;
  try {
    i = h.only(e);
  } catch {
    i = null;
  }
  if (!g(i))
    return s && console.warn(
      "asChild expects a single React element child (e.g. <a> or <Link>)."
    ), null;
  const u = i.props;
  s && c && y(u.children) && console.warn(
    `asChild replaces the child element's children with component anatomy. Pass an empty element (e.g. <a href="…" />).`
  );
  const f = { ...t };
  delete f.type, o && (f["aria-disabled"] = !0, l && (f.className = m(
    typeof f.className == "string" ? f.className : void 0,
    l
  )));
  const a = b(f, u);
  o && (a.onClick = p, a.onAuxClick = p);
  const d = v(i);
  return C(i, {
    ...a,
    ref: R(n, d),
    children: r
  });
}
export {
  R as composeRefs,
  v as getElementRef,
  b as mergeSlotProps,
  V as renderAsChild
};
//# sourceMappingURL=slot.js.map
