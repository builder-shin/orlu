import { jsx as p } from "react/jsx-runtime";
import { forwardRef as b, useRef as v, useCallback as y } from "react";
import x from "simplebar-react";
import './simplebar-vendor.css';/* empty css                      */
import N from "./Scrollbar.module.scss.js";
const S = b(function({
  children: a,
  color: s,
  alwaysVisible: i = !1,
  className: n,
  style: c,
  onScroll: e,
  ...f
}, r) {
  const o = v(void 0), m = y(
    (t) => {
      var l;
      (l = o.current) == null || l.call(o), o.current = void 0, t && e && (t.addEventListener("scroll", e), o.current = () => t.removeEventListener("scroll", e)), typeof r == "function" ? r(t) : r && (r.current = t);
    },
    [e, r]
  ), d = {
    ...c,
    ...s ? { "--scrollbar-color": `var(${s})` } : null
  }, u = [N.scrollbar, n].filter(Boolean).join(" ");
  return /* @__PURE__ */ p(
    x,
    {
      ...f,
      autoHide: !i,
      scrollableNodeProps: { ref: m },
      className: u,
      style: d,
      tabIndex: -1,
      children: a
    }
  );
});
export {
  S as default
};
//# sourceMappingURL=Scrollbar.js.map
