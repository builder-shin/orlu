import { jsxs as t, jsx as o } from "react/jsx-runtime";
import I from "../icon-button/IconButton.js";
import i from "../icon/Icon.js";
import x from "../reaction-button/ReactionButton.js";
import __y from "@orlu/compass-icons/components/check-circle-outline.js";const y=__y&&__y.default?__y.default:__y;
import __B from "@orlu/compass-icons/components/emoticon-plus-outline.js";const B=__B&&__B.default?__B.default:__B;
import a from "./ReactionsRow.module.scss.js";
const g = [
  { emoji: "👍", count: 1 },
  { emoji: "😀", count: 4 },
  { emoji: "🙌", count: 1 }
];
function T({
  reactions: n = g,
  showAddReaction: c = !1,
  acknowledged: l = !1,
  acknowledgeCount: m = 0,
  currentUserAcknowledged: e = !1,
  onAddReaction: p,
  onReactionClick: s,
  onAcknowledge: f,
  acknowledgeLabel: _ = "Acknowledge",
  acknowledgeAriaLabel: d = "Acknowledge message",
  addReactionLabel: u = "Add reaction",
  formatReactionLabel: h,
  className: w = "",
  ...N
}) {
  const b = [a["reactions-row"], w].filter(Boolean).join(" ");
  return /* @__PURE__ */ t("div", { className: b, ...N, children: [
    l && /* @__PURE__ */ t(
      "button",
      {
        type: "button",
        className: [
          a["reactions-row__ack"],
          e ? a["reactions-row__ack--active"] : ""
        ].filter(Boolean).join(" "),
        onClick: f,
        "aria-pressed": e,
        "aria-label": d,
        children: [
          /* @__PURE__ */ o("span", { className: a["reactions-row__ack-icon"], "aria-hidden": !0, children: /* @__PURE__ */ o(i, { size: "16", glyph: /* @__PURE__ */ o(y, {}) }) }),
          e ? /* @__PURE__ */ o("span", { className: a["reactions-row__ack-count"], children: m }) : /* @__PURE__ */ o("span", { className: a["reactions-row__ack-label"], children: _ })
        ]
      }
    ),
    /* @__PURE__ */ t("div", { className: a["reactions-row__buttons"], children: [
      n.map(({ emoji: r, count: j, byCurrentUser: k }) => /* @__PURE__ */ o(
        x,
        {
          emoji: r,
          count: j,
          byCurrentUser: k,
          formatLabel: h,
          onClick: () => s == null ? void 0 : s(r)
        },
        r
      )),
      c && /* @__PURE__ */ o(
        I,
        {
          "aria-label": u,
          className: a["reactions-row__add-reaction"],
          size: "x-small",
          onClick: p,
          icon: /* @__PURE__ */ o(i, { size: "16", glyph: /* @__PURE__ */ o(B, {}) })
        }
      )
    ] })
  ] });
}
export {
  T as default
};
//# sourceMappingURL=ReactionsRow.js.map
