import { jsxs as i, jsx as e } from "react/jsx-runtime";
import l from "../icon/Icon.js";
import __g from "@orlu/compass-icons/components/arrow-down.js";const g=__g&&__g.default?__g.default:__g;
import __w from "@orlu/compass-icons/components/close.js";const w=__w&&__w.default?__w.default:__w;
import n from "./NewMessageBanner.module.scss.js";
function _(a, s) {
  if (typeof a == "string")
    return typeof s == "string" ? `${a}, ${s}` : a;
}
function C({
  className: a = "",
  type: s = "jump-to-unreads",
  countLabel: r,
  onClick: m,
  onDismiss: o,
  jumpLabel: t = "Jump to unreads",
  jumpAriaLabel: u,
  newRepliesLabel: d = "New replies",
  dismissLabel: p = "Dismiss"
}) {
  const c = n[`new-message-banner--type-${s === "jump-to-unreads" ? "jump-to-unreads" : "new-replies"}`], f = [n["new-message-banner"], c, a].filter(Boolean).join(" ");
  return /* @__PURE__ */ i("div", { className: f, children: [
    /* @__PURE__ */ e(
      "button",
      {
        className: n["new-message-banner__main"],
        type: "button",
        onClick: m,
        "aria-label": s === "jump-to-unreads" ? u ?? _(t, r) : void 0,
        children: /* @__PURE__ */ i("span", { className: n["new-message-banner__left"], children: [
          /* @__PURE__ */ e("span", { className: n["new-message-banner__icon"], "aria-hidden": !0, children: /* @__PURE__ */ e(l, { size: "16", glyph: /* @__PURE__ */ e(g, {}) }) }),
          /* @__PURE__ */ e("span", { className: n["new-message-banner__jump-label"], children: s === "jump-to-unreads" ? t : d })
        ] })
      }
    ),
    s === "jump-to-unreads" && r != null && /* @__PURE__ */ e("span", { className: n["new-message-banner__count"], "aria-hidden": !0, children: r }),
    o != null && /* @__PURE__ */ e(
      "button",
      {
        className: n["new-message-banner__dismiss"],
        type: "button",
        onClick: o,
        "aria-label": p,
        children: /* @__PURE__ */ e(l, { size: "16", glyph: /* @__PURE__ */ e(w, {}) })
      }
    )
  ] });
}
export {
  C as default
};
//# sourceMappingURL=NewMessageBanner.js.map
