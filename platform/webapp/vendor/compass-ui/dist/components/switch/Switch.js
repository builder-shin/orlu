import { jsxs as e, jsx as l } from "react/jsx-runtime";
import { forwardRef as j, useId as k } from "react";
import { useControllable as y } from "../../hooks/use-controllable.js";
import { toKebab as S } from "../../utils/string.js";
import s from "./Switch.module.scss.js";
const z = j(function({
  className: n = "",
  size: r = "medium",
  children: a,
  secondaryLabel: t,
  semiBold: h = !1,
  id: m,
  checked: i,
  defaultChecked: o,
  disabled: d,
  onChange: w,
  ...p
}, u) {
  const _ = k(), c = m ?? _, [f, N] = y(
    i,
    o,
    w
  ), b = s[`switch--size-${S(r)}`], C = h ? s["switch--semi-bold"] : "", x = t != null ? s["switch--with-secondary"] : "", g = [
    s.switch,
    b,
    C,
    x,
    n
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ e("label", { className: g, htmlFor: c, children: [
    (a != null || t != null) && /* @__PURE__ */ e("span", { className: s.switch__labels, children: [
      a != null && /* @__PURE__ */ l("span", { className: s.switch__label, children: a }),
      t != null && /* @__PURE__ */ l("span", { className: s["switch__secondary-label"], children: t })
    ] }),
    /* @__PURE__ */ e("span", { className: s.switch__track, children: [
      /* @__PURE__ */ l(
        "input",
        {
          ref: u,
          id: c,
          type: "checkbox",
          role: "switch",
          className: s.switch__input,
          checked: i,
          defaultChecked: o,
          disabled: d,
          "aria-checked": f,
          onChange: N,
          ...p
        }
      ),
      /* @__PURE__ */ l("span", { className: s.switch__knob, "aria-hidden": !0 })
    ] })
  ] });
});
z.displayName = "Switch";
export {
  z as default
};
//# sourceMappingURL=Switch.js.map
