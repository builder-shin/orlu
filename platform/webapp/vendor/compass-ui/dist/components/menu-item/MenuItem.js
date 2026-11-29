import { jsx as e, jsxs as n } from "react/jsx-runtime";
import { forwardRef as x } from "react";
import __M from "@orlu/compass-icons/components/emoticon-happy-outline.js";const M=__M&&__M.default?__M.default:__M;
import __j from "@orlu/compass-icons/components/check.js";const j=__j&&__j.default?__j.default:__j;
import r, { IconSlotContext as o } from "../icon/Icon.js";
import y from "../tag/Tag.js";
import B from "../mention-badge/MentionBadge.js";
import i from "./MenuItem.module.scss.js";
const k = x(function({
  label: c,
  secondaryLabel: m,
  secondaryLabelPosition: t = "below",
  leadingVisual: u,
  leadingElement: d = !0,
  trailingVisual: a,
  trailingElement: _ = !1,
  customStatusEmoji: s,
  tag: h = !1,
  tagLabel: p = "NEW",
  mentionCount: l,
  destructive: f = !1,
  active: v = !1,
  className: N = "",
  disabled: g,
  type: I = "button",
  ...b
}, w) {
  const z = [
    i["menu-item"],
    f ? i["menu-item--destructive"] : "",
    v ? i["menu-item--active"] : "",
    N
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ e(
    "button",
    {
      ref: w,
      className: z,
      type: I,
      disabled: g,
      ...b,
      children: /* @__PURE__ */ n("div", { className: i["menu-item__content"], children: [
        d && /* @__PURE__ */ e("div", { className: i["menu-item__left"], children: /* @__PURE__ */ e("span", { className: i["menu-item__leading-visual"], "aria-hidden": !0, children: /* @__PURE__ */ e(o.Provider, { value: { size: "16" }, children: u ?? /* @__PURE__ */ e(r, { glyph: /* @__PURE__ */ e(M, {}), size: "16" }) }) }) }),
        /* @__PURE__ */ n("div", { className: i["menu-item__middle"], children: [
          /* @__PURE__ */ n("div", { className: i["menu-item__top-row"], children: [
            /* @__PURE__ */ e("span", { className: i["menu-item__label"], children: c }),
            m && t === "inline" && /* @__PURE__ */ e("span", { className: i["menu-item__secondary-label-inline"], children: m }),
            s && /* @__PURE__ */ e("span", { className: i["menu-item__custom-status"], "aria-hidden": !0, children: s }),
            h && /* @__PURE__ */ e(y, { label: p }),
            l != null && l > 0 && /* @__PURE__ */ e(
              B,
              {
                count: l,
                location: "menu-item",
                size: "small"
              }
            )
          ] }),
          m && t === "below" && /* @__PURE__ */ e("div", { className: i["menu-item__bottom-row"], children: /* @__PURE__ */ e("span", { className: i["menu-item__secondary-label-below"], children: m }) })
        ] }),
        _ && /* @__PURE__ */ e("div", { className: i["menu-item__right"], children: /* @__PURE__ */ e(
          "span",
          {
            className: [
              i["menu-item__trailing-visual"],
              a ? "" : i["menu-item__trailing-visual--check"]
            ].filter(Boolean).join(" "),
            children: /* @__PURE__ */ e(o.Provider, { value: { size: "16" }, children: a ?? /* @__PURE__ */ e(r, { glyph: /* @__PURE__ */ e(j, {}), size: "16" }) })
          }
        ) })
      ] })
    }
  );
});
k.displayName = "MenuItem";
export {
  k as default
};
//# sourceMappingURL=MenuItem.js.map
