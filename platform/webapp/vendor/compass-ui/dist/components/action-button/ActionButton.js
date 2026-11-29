import { jsxs as i, Fragment as y, jsx as e } from "react/jsx-runtime";
import { forwardRef as A } from "react";
import { IconSlotContext as s } from "../icon/Icon.js";
import { renderAsChild as P } from "../../utils/slot.js";
import t from "./ActionButton.module.scss.js";
const w = A(function(a, o) {
  if (a.asChild) {
    const {
      icon: f,
      label: v,
      destructive: p = !1,
      className: C,
      disabled: N,
      children: _,
      asChild: F,
      ...B
    } = a, j = [
      t["action-button"],
      p ? t["action-button--destructive"] : "",
      C ?? ""
    ].filter(Boolean).join(" "), x = /* @__PURE__ */ i(y, { children: [
      /* @__PURE__ */ e("span", { className: t["action-button__icon"], "aria-hidden": !0, children: /* @__PURE__ */ e(s.Provider, { value: { size: "20" }, children: f }) }),
      /* @__PURE__ */ e("span", { className: t["action-button__label"], children: v })
    ] });
    return P({
      child: _,
      props: {
        ...B,
        className: j
      },
      ref: o,
      content: x,
      disabled: !!N,
      disabledClassName: t["action-button--disabled"],
      warnOnChildContent: !0
    });
  }
  const {
    icon: l,
    label: c,
    active: n,
    destructive: r = !1,
    className: d,
    disabled: u,
    type: m = "button",
    asChild: g,
    ...b
  } = a, h = [
    t["action-button"],
    n ? t["action-button--active"] : "",
    r ? t["action-button--destructive"] : "",
    d ?? ""
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ i(
    "button",
    {
      ref: o,
      className: h,
      type: m,
      disabled: u,
      "aria-pressed": n === void 0 ? void 0 : n,
      ...b,
      children: [
        /* @__PURE__ */ e("span", { className: t["action-button__icon"], "aria-hidden": !0, children: /* @__PURE__ */ e(s.Provider, { value: { size: "20" }, children: l }) }),
        /* @__PURE__ */ e("span", { className: t["action-button__label"], children: c })
      ]
    }
  );
});
w.displayName = "ActionButton";
export {
  w as default
};
//# sourceMappingURL=ActionButton.js.map
