import { jsxs as p, jsx as r } from "react/jsx-runtime";
import n from "../icon/Icon.js";
import __u from "@orlu/compass-icons/components/arrow-up.js";const u=__u&&__u.default?__u.default:__u;
import __c from "@orlu/compass-icons/components/arrow-down.js";const c=__c&&__c.default?__c.default:__c;
import e from "./MoreUnreadsBanner.module.scss.js";
function y({
  className: o = "",
  direction: s = "up",
  size: a = "medium",
  onClick: t,
  label: i = "More unreads"
}) {
  const m = e[`more-unreads-banner--size-${a.toLowerCase()}`], l = [e["more-unreads-banner"], m, o].filter(Boolean).join(" ");
  return /* @__PURE__ */ p("button", { className: l, type: "button", onClick: t, children: [
    /* @__PURE__ */ r("span", { className: e["more-unreads-banner__icon"], "aria-hidden": !0, children: s === "up" ? /* @__PURE__ */ r(n, { size: "12", glyph: /* @__PURE__ */ r(u, {}) }) : /* @__PURE__ */ r(n, { size: "12", glyph: /* @__PURE__ */ r(c, {}) }) }),
    /* @__PURE__ */ r("span", { className: e["more-unreads-banner__label"], children: i })
  ] });
}
export {
  y as default
};
//# sourceMappingURL=MoreUnreadsBanner.js.map
