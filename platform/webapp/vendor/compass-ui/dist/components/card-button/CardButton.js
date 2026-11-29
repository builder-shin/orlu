import { jsxs as s, jsx as t } from "react/jsx-runtime";
import { forwardRef as f } from "react";
import ___ from "@orlu/compass-icons/components/check-circle.js";const _=___&&___.default?___.default:___;
import b, { IconSlotContext as C } from "../icon/Icon.js";
import a from "./CardButton.module.scss.js";
const N = f(
  function({
    icon: c,
    title: i,
    description: o,
    selected: r = !1,
    className: d = "",
    type: l = "button",
    role: n,
    disabled: u,
    ...m
  }, p) {
    const e = n === "radio", h = [
      a["card-button"],
      r && a["card-button--selected"],
      d
    ].filter(Boolean).join(" ");
    return /* @__PURE__ */ s(
      "button",
      {
        ref: p,
        type: l,
        role: n,
        disabled: u,
        className: h,
        "aria-checked": e ? r : void 0,
        "aria-pressed": e ? void 0 : r,
        ...m,
        children: [
          /* @__PURE__ */ t("span", { className: a["card-button__icon"], "aria-hidden": !0, children: /* @__PURE__ */ t(C.Provider, { value: { size: "24" }, children: c }) }),
          /* @__PURE__ */ s("span", { className: a["card-button__text"], children: [
            /* @__PURE__ */ t("span", { className: a["card-button__title"], children: i }),
            o != null && /* @__PURE__ */ t("span", { className: a["card-button__description"], children: o })
          ] }),
          /* @__PURE__ */ t("span", { className: a["card-button__check"], "aria-hidden": !0, children: /* @__PURE__ */ t(b, { glyph: /* @__PURE__ */ t(_, {}), size: "20" }) })
        ]
      }
    );
  }
);
N.displayName = "CardButton";
export {
  N as default
};
//# sourceMappingURL=CardButton.js.map
