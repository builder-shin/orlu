import { jsxs as c, jsx as a } from "react/jsx-runtime";
import p from "../button/Button.js";
import _ from "../icon-button/IconButton.js";
import h, { IconSlotContext as d } from "../icon/Icon.js";
import __C from "@orlu/compass-icons/components/close.js";const C=__C&&__C.default?__C.default:__C;
import { mergeClassNames as N } from "../../utils/props.js";
import e from "./GlobalBanner.module.scss.js";
function k({
  className: i = "",
  message: m,
  type: n = "general",
  leadingIcon: r,
  actionLabel: o,
  onAction: t,
  onDismiss: s,
  dismissLabel: b = "Dismiss",
  dismissButtonProps: l
}) {
  const f = n !== "general" ? e[`global-banner--type-${n.toLowerCase()}`] : "", g = [e["global-banner"], f, i].filter(Boolean).join(" ");
  return /* @__PURE__ */ c("div", { className: g, role: "banner", children: [
    /* @__PURE__ */ c("div", { className: e["global-banner__content"], children: [
      r != null && /* @__PURE__ */ a("span", { className: e["global-banner__icon"], "aria-hidden": !0, children: /* @__PURE__ */ a(d.Provider, { value: { size: "16" }, children: r }) }),
      /* @__PURE__ */ a("span", { className: e["global-banner__message"], children: m }),
      o != null && /* @__PURE__ */ a(
        p,
        {
          className: e["global-banner__action"],
          appearance: "default",
          emphasis: "tertiary",
          size: "x-small",
          onClick: t,
          children: o
        }
      )
    ] }),
    s != null && /* @__PURE__ */ a(
      _,
      {
        ...l,
        className: N(
          e["global-banner__dismiss"],
          l == null ? void 0 : l.className
        ),
        "aria-label": b,
        size: "small",
        icon: /* @__PURE__ */ a(h, { glyph: /* @__PURE__ */ a(C, {}), size: "16" }),
        onClick: s
      }
    )
  ] });
}
export {
  k as default
};
//# sourceMappingURL=GlobalBanner.js.map
