import { jsx as a, jsxs as r, Fragment as i } from "react/jsx-runtime";
import _ from "../icon/Icon.js";
import __h from "@orlu/compass-icons/components/creation-outline.js";const h=__h&&__h.default?__h.default:__h;
import e from "./MessageSeparator.module.scss.js";
const N = {
  date: "Today",
  "new-messages": "New messages",
  "reply-count": "4 replies"
};
function b({
  type: s = "date",
  label: l,
  showAiSummary: n = !1,
  onSummarize: o,
  summarizeLabel: m = "Summarize",
  summarizeAriaLabel: c = "Summarize new messages with AI",
  className: d = "",
  ...p
}) {
  const g = l ?? N[s], u = [
    e["message-separator"],
    e[`message-separator--${s === "new-messages" ? "new" : s === "reply-count" ? "reply" : "date"}`],
    d
  ].filter(Boolean).join(" "), t = /* @__PURE__ */ r("div", { className: e["message-separator__label"], children: [
    /* @__PURE__ */ a("span", { className: e["message-separator__text"], children: g }),
    s === "new-messages" && n && /* @__PURE__ */ r(
      "button",
      {
        type: "button",
        className: e["message-separator__summarize"],
        onClick: o,
        "aria-label": c,
        children: [
          /* @__PURE__ */ a(
            "span",
            {
              className: e["message-separator__summarize-icon"],
              "aria-hidden": !0,
              children: /* @__PURE__ */ a(_, { size: "12", glyph: /* @__PURE__ */ a(h, {}) })
            }
          ),
          m
        ]
      }
    )
  ] });
  return /* @__PURE__ */ a("div", { className: u, role: "separator", ...p, children: s === "reply-count" ? /* @__PURE__ */ r(i, { children: [
    /* @__PURE__ */ a(
      "div",
      {
        className: e["message-separator__reply-gutter"],
        "aria-hidden": !0,
        children: /* @__PURE__ */ a("div", { className: e["message-separator__reply-line-start"] })
      }
    ),
    t,
    /* @__PURE__ */ a("div", { className: e["message-separator__line"], "aria-hidden": !0 })
  ] }) : /* @__PURE__ */ r(i, { children: [
    /* @__PURE__ */ a("div", { className: e["message-separator__line"], "aria-hidden": !0 }),
    t,
    /* @__PURE__ */ a("div", { className: e["message-separator__line"], "aria-hidden": !0 })
  ] }) });
}
export {
  b as default
};
//# sourceMappingURL=MessageSeparator.js.map
