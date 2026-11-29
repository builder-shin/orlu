import { jsx as e } from "react/jsx-runtime";
import r from "./ProgressBar.module.scss.js";
function b(s) {
  return s >= 90 ? r["progress-bar__fill--danger"] : s >= 70 ? r["progress-bar__fill--warning"] : r["progress-bar__fill--success"];
}
function u({
  value: s = 0,
  size: o = "large",
  semanticColors: i = !1,
  indeterminate: a = !1,
  "aria-label": n = "Progress",
  className: t = "",
  ...f
}) {
  const l = Math.min(100, Math.max(0, s)), g = o === "small" ? r["progress-bar--size-small"] : r["progress-bar--size-large"], p = i && !a ? b(l) : r["progress-bar__fill--default"];
  return /* @__PURE__ */ e(
    "div",
    {
      ...f,
      role: "progressbar",
      "aria-valuenow": a ? void 0 : l,
      "aria-valuemin": 0,
      "aria-valuemax": 100,
      "aria-label": n,
      className: [
        r["progress-bar"],
        g,
        a ? r["progress-bar--indeterminate"] : "",
        t
      ].filter(Boolean).join(" "),
      children: /* @__PURE__ */ e(
        "div",
        {
          className: [r["progress-bar__fill"], p].filter(Boolean).join(" "),
          style: a ? void 0 : { width: `${l}%` }
        }
      )
    }
  );
}
export {
  u as default
};
//# sourceMappingURL=ProgressBar.js.map
