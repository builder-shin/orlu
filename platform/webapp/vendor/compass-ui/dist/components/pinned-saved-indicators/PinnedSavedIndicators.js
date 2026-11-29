import { jsxs as e, jsx as i } from "react/jsx-runtime";
import __c from "@orlu/compass-icons/components/pin-outline.js";const c=__c&&__c.default?__c.default:__c;
import __t from "@orlu/compass-icons/components/bookmark-outline.js";const t=__t&&__t.default?__t.default:__t;
import n from "../icon/Icon.js";
import a from "./PinnedSavedIndicators.module.scss.js";
function f({
  className: d = "",
  "aria-label": s = "Pinned and Saved",
  pinnedLabel: r = "Pinned",
  savedLabel: l = "Saved"
}) {
  const o = [a["pinned-saved-indicators"], d].filter(Boolean).join(" ");
  return /* @__PURE__ */ e("div", { className: o, "aria-label": s, children: [
    /* @__PURE__ */ e("div", { className: a["pinned-saved-indicators__icons"], children: [
      /* @__PURE__ */ i(n, { size: "12", glyph: /* @__PURE__ */ i(c, {}), "aria-hidden": !0 }),
      /* @__PURE__ */ i(n, { size: "12", glyph: /* @__PURE__ */ i(t, {}), "aria-hidden": !0 })
    ] }),
    /* @__PURE__ */ e("div", { className: a["pinned-saved-indicators__labels"], children: [
      /* @__PURE__ */ i("span", { className: a["pinned-saved-indicators__label"], children: r }),
      /* @__PURE__ */ i("span", { className: a["pinned-saved-indicators__sep"], "aria-hidden": !0, children: "•" }),
      /* @__PURE__ */ i("span", { className: a["pinned-saved-indicators__label"], children: l })
    ] })
  ] });
}
export {
  f as default
};
//# sourceMappingURL=PinnedSavedIndicators.js.map
