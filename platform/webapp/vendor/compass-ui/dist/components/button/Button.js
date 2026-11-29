import { jsx as e, jsxs as z, Fragment as G } from "react/jsx-runtime";
import { forwardRef as H, isValidElement as o } from "react";
import { IconSlotContext as r } from "../icon/Icon.js";
import C from "../spinner/Spinner.js";
import { renderAsChild as J } from "../../utils/slot.js";
import { toKebab as I } from "../../utils/string.js";
import a from "./Button.module.scss.js";
const y = {
  "x-small": "12",
  small: "12",
  medium: "16",
  large: "20"
};
function S({
  appearance: m = "default",
  className: i = "",
  destructive: n = !1,
  emphasis: t = "primary",
  size: d = "medium"
}) {
  return [
    a.button,
    a[`button--emphasis-${I(t)}`],
    a[`button--size-${I(d)}`],
    m === "inverted" ? a["button--appearance-inverted"] : "",
    n ? a["button--destructive"] : "",
    i
  ].filter(Boolean).join(" ");
}
const Q = H(function(i, n) {
  if (i.asChild) {
    const {
      appearance: f = "default",
      className: L = "",
      destructive: R = !1,
      emphasis: $ = "primary",
      children: F,
      leadingIcon: v,
      loading: s = !1,
      size: g = "medium",
      trailingIcon: N,
      disabled: K,
      asChild: W,
      ...M
    } = i, O = S({
      appearance: f,
      className: L,
      destructive: R,
      emphasis: $,
      size: g
    }), u = y[g], V = s || o(v), Z = !!(K || s), _ = F, k = V ? /* @__PURE__ */ e("span", { className: a["button__icon-slot"], "aria-hidden": !0, children: s ? /* @__PURE__ */ e(
      C,
      {
        size: u,
        inverted: f === "inverted"
      }
    ) : /* @__PURE__ */ e(r.Provider, { value: { size: u }, children: v }) }) : null, q = !s && o(N) ? /* @__PURE__ */ e("span", { className: a["button__icon-slot"], "aria-hidden": !0, children: /* @__PURE__ */ e(r.Provider, { value: { size: u }, children: N }) }) : null;
    return J({
      child: _,
      props: {
        ...M,
        className: O,
        ...s ? { "aria-busy": !0 } : null
      },
      ref: n,
      content: /* @__PURE__ */ z(G, { children: [
        k,
        /* @__PURE__ */ e("span", { className: a.button__label, children: _.props.children }),
        q
      ] }),
      disabled: Z,
      disabledClassName: a["button--disabled"]
    });
  }
  const {
    appearance: t = "default",
    className: d = "",
    destructive: B = !1,
    emphasis: x = "primary",
    children: P,
    leadingIcon: p,
    loading: l = !1,
    size: h = "medium",
    trailingIcon: b,
    disabled: j,
    type: w = "button",
    asChild: T,
    ...D
  } = i, A = S({
    appearance: t,
    className: d,
    destructive: B,
    emphasis: x,
    size: h
  }), c = y[h], E = l || o(p);
  return /* @__PURE__ */ z(
    "button",
    {
      ref: n,
      className: A,
      type: w,
      disabled: !!(j || l),
      ...D,
      children: [
        E ? /* @__PURE__ */ e("span", { className: a["button__icon-slot"], "aria-hidden": !0, children: l ? /* @__PURE__ */ e(
          C,
          {
            size: c,
            inverted: t === "inverted"
          }
        ) : /* @__PURE__ */ e(r.Provider, { value: { size: c }, children: p }) }) : null,
        /* @__PURE__ */ e("span", { className: a.button__label, children: P }),
        !l && o(b) ? /* @__PURE__ */ e("span", { className: a["button__icon-slot"], "aria-hidden": !0, children: /* @__PURE__ */ e(r.Provider, { value: { size: c }, children: b }) }) : null
      ]
    }
  );
});
Q.displayName = "Button";
export {
  Q as default
};
//# sourceMappingURL=Button.js.map
