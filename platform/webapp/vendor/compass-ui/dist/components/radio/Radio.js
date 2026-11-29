import { jsxs as g, jsx as o } from "react/jsx-runtime";
import { forwardRef as j, useId as v } from "react";
import { useControllable as x } from "../../hooks/use-controllable.js";
import { toKebab as y } from "../../utils/string.js";
import a from "./Radio.module.scss.js";
const z = j(function({
  className: n = "",
  size: t = "medium",
  invalid: s = !1,
  children: i,
  id: d,
  checked: r,
  defaultChecked: e,
  disabled: m,
  onChange: c,
  name: p,
  value: f,
  ...u
}, _) {
  const N = v(), l = d ?? N, [, b] = x(r, e, c), C = a[`radio--size-${y(t)}`], h = s ? a["radio--invalid"] : "", R = [a.radio, C, h, n].filter(Boolean).join(" ");
  return /* @__PURE__ */ g("label", { className: R, htmlFor: l, children: [
    /* @__PURE__ */ o(
      "input",
      {
        ref: _,
        id: l,
        type: "radio",
        name: p,
        value: f,
        className: a.radio__input,
        checked: r,
        defaultChecked: e,
        disabled: m,
        "aria-invalid": s ? !0 : void 0,
        onChange: b,
        ...u
      }
    ),
    /* @__PURE__ */ o("span", { className: a.radio__circle, children: /* @__PURE__ */ o("span", { className: a.radio__dot, "aria-hidden": !0 }) }),
    i != null && /* @__PURE__ */ o("span", { className: a.radio__label, children: i })
  ] });
});
z.displayName = "Radio";
export {
  z as default
};
//# sourceMappingURL=Radio.js.map
