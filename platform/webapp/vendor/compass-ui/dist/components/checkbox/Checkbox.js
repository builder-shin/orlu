import { jsxs as y, jsx as e } from "react/jsx-runtime";
import { forwardRef as E, useRef as j, useImperativeHandle as z, useId as R, useEffect as w } from "react";
import { useControllable as B } from "../../hooks/use-controllable.js";
import H from "../icon/Icon.js";
import __K from "@orlu/compass-icons/components/check.js";const K=__K&&__K.default?__K.default:__K;
import __M from "@orlu/compass-icons/components/minus.js";const M=__M&&__M.default?__M.default:__M;
import { toKebab as S } from "../../utils/string.js";
import o from "./Checkbox.module.scss.js";
const F = {
  small: "10",
  medium: "12",
  large: "16"
}, P = {
  check: K,
  minus: M
}, T = E(function({
  className: h = "",
  indeterminate: c = !1,
  size: l = "medium",
  invalid: a = !1,
  children: r,
  id: p,
  checked: i,
  defaultChecked: m,
  disabled: f,
  onChange: b,
  ...d
}, x) {
  const n = j(null);
  z(x, () => n.current);
  const C = R(), u = p ?? C, [k, I] = B(
    i,
    m,
    b
  ), t = c ? "minus" : k ? "check" : null;
  w(() => {
    const s = n.current;
    s && (s.indeterminate = c);
  }, [c]);
  const _ = o[`checkbox--size-${S(l)}`], N = a ? o["checkbox--invalid"] : "", g = c ? o["checkbox--indeterminate"] : "", v = [
    o.checkbox,
    _,
    N,
    g,
    h
  ].filter(Boolean).join(" "), O = F[l];
  return /* @__PURE__ */ y("label", { className: v, htmlFor: u, children: [
    /* @__PURE__ */ e(
      "input",
      {
        ref: n,
        id: u,
        type: "checkbox",
        className: o.checkbox__input,
        checked: i,
        defaultChecked: m,
        disabled: f,
        "aria-invalid": a ? !0 : void 0,
        onChange: I,
        ...d,
        ...c ? { "aria-checked": "mixed" } : {}
      }
    ),
    /* @__PURE__ */ e("span", { className: o.checkbox__box, children: t !== null && (() => {
      const s = P[t];
      return /* @__PURE__ */ e("span", { className: o.checkbox__icon, children: /* @__PURE__ */ e(H, { glyph: /* @__PURE__ */ e(s, {}), size: O }) }, t);
    })() }),
    r != null && /* @__PURE__ */ e("span", { className: o.checkbox__label, children: r })
  ] });
});
T.displayName = "Checkbox";
export {
  T as default
};
//# sourceMappingURL=Checkbox.js.map
