import { jsxs as l, Fragment as V, jsx as a } from "react/jsx-runtime";
import { forwardRef as W } from "react";
import { IconSlotContext as z } from "../icon/Icon.js";
import y from "../spinner/Spinner.js";
import { renderAsChild as X } from "../../utils/slot.js";
import { toKebab as Y } from "../../utils/string.js";
import e from "./IconButton.module.scss.js";
const B = {
  "x-small": "12",
  small: "16",
  medium: "20",
  large: "24"
};
function I({
  className: f = "",
  count: t,
  destructive: o = !1,
  padding: s = "default",
  rounded: c = !1,
  size: n = "medium",
  style: r = "default",
  active: u = !1,
  toggled: i
}) {
  return [
    e["icon-button"],
    e[`icon-button--size-${Y(n)}`],
    s === "compact" ? e["icon-button--padding-compact"] : "",
    r === "inverted" ? e["icon-button--style-inverted"] : "",
    o ? e["icon-button--destructive"] : "",
    c ? e["icon-button--rounded"] : "",
    i ? e["icon-button--toggled"] : "",
    u ? e["icon-button--active"] : "",
    t !== void 0 ? e["icon-button--has-count"] : "",
    f
  ].filter(Boolean).join(" ");
}
const ee = W(function(t, o) {
  if (t.asChild) {
    const {
      active: g = !1,
      className: A = "",
      count: b,
      destructive: E = !1,
      icon: F,
      loading: d = !1,
      padding: K = "default",
      rounded: U = !1,
      size: N = "medium",
      style: C = "default",
      unreadBadge: Z = !1,
      disabled: $,
      children: k,
      "aria-label": q,
      asChild: te,
      ...G
    } = t, H = I({
      className: A,
      count: b,
      destructive: E,
      padding: K,
      rounded: U,
      size: N,
      style: C,
      active: g
    }), _ = B[N], J = !!($ || d), M = b !== void 0, Q = /* @__PURE__ */ l(V, { children: [
      /* @__PURE__ */ l("span", { className: e["icon-button__icon-slot"], "aria-hidden": !0, children: [
        d ? /* @__PURE__ */ a(y, { size: _, inverted: C === "inverted" }) : /* @__PURE__ */ a(z.Provider, { value: { size: _ }, children: F }),
        Z && !d && /* @__PURE__ */ a("span", { className: e["icon-button__unread-badge"] })
      ] }),
      M && /* @__PURE__ */ a("span", { className: e["icon-button__count"], children: b })
    ] });
    return X({
      child: k,
      props: {
        ...G,
        className: H,
        "aria-label": q,
        "data-active": g ? "true" : void 0,
        ...d ? { "aria-busy": !0 } : null
      },
      ref: o,
      content: Q,
      disabled: J,
      disabledClassName: e["icon-button--disabled"],
      warnOnChildContent: !0
    });
  }
  const {
    active: s = !1,
    className: c = "",
    count: n,
    destructive: r = !1,
    icon: u,
    loading: i = !1,
    padding: S = "default",
    rounded: x = !1,
    size: v = "medium",
    style: p = "default",
    toggled: m,
    unreadBadge: O = !1,
    disabled: j,
    type: w = "button",
    "aria-label": D,
    asChild: ae,
    ...L
  } = t, P = I({
    className: c,
    count: n,
    destructive: r,
    padding: S,
    rounded: x,
    size: v,
    style: p,
    active: s,
    toggled: m
  }), h = B[v], R = !!(j || i), T = n !== void 0;
  return /* @__PURE__ */ l(
    "button",
    {
      ref: o,
      className: P,
      type: w,
      disabled: R,
      "aria-label": D,
      "aria-pressed": m === void 0 ? void 0 : m,
      "data-active": s ? "true" : void 0,
      ...L,
      children: [
        /* @__PURE__ */ l("span", { className: e["icon-button__icon-slot"], "aria-hidden": !0, children: [
          i ? /* @__PURE__ */ a(y, { size: h, inverted: p === "inverted" }) : /* @__PURE__ */ a(z.Provider, { value: { size: h }, children: u }),
          O && !i && /* @__PURE__ */ a("span", { className: e["icon-button__unread-badge"] })
        ] }),
        T && /* @__PURE__ */ a("span", { className: e["icon-button__count"], children: n })
      ]
    }
  );
});
ee.displayName = "IconButton";
export {
  B as ICON_BUTTON_ICON_SIZES,
  ee as default
};
//# sourceMappingURL=IconButton.js.map
