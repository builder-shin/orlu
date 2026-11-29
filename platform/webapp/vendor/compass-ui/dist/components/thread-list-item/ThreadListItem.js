import { jsxs as r, jsx as t } from "react/jsx-runtime";
import __E from "@orlu/compass-icons/components/dots-horizontal.js";const E=__E&&__E.default?__E.default:__E;
import M from "../icon/Icon.js";
import j from "../icon-button/IconButton.js";
import z from "../tag/Tag.js";
import P from "../mention-badge/MentionBadge.js";
import S from "../unread-badge/UnreadBadge.js";
import L from "../user-avatar-group/UserAvatarGroup.js";
import e from "./ThreadListItem.module.scss.js";
const F = [
  { key: "leonard", name: "Leonard Riley" },
  { key: "aiko", name: "Aiko Tan" },
  { key: "arjun", name: "Arjun Patel" },
  { key: "marco", name: "Marco Rinaldi" },
  { key: "sofia", name: "Sofia Bauer" }
], K = (i) => i === 1 ? "1 reply" : `${i} replies`, U = (i) => `${i} mention${i === 1 ? "" : "s"}`;
function X({
  active: i = !1,
  badge: n = "none",
  mentionCount: o = 1,
  authorName: u = "Martin Kraft",
  channelLabel: N = "ENTERPRISE TEAM",
  previewText: f = "Do we have a guideline for what minimum width we should support in the system console? I know that…",
  timestamp: v = "5 mins ago",
  replyCount: y = 3,
  participants: d,
  threadTitle: m,
  className: g = "",
  onClick: a,
  onMenuClick: c,
  formatReplyCount: w = K,
  formatMentionLabel: A = U,
  unreadLabel: I = "unread",
  menuLabel: T = "Thread actions"
}) {
  const h = d === void 0 ? F : d, R = h.length > 0, _ = !i && (n === "unread" || n === "mention"), b = w(y), x = [
    e["thread-list-item"],
    i ? e["thread-list-item--active"] : "",
    g
  ].filter(Boolean).join(" "), p = n === "mention" ? A(o) : n === "unread" ? I : void 0, B = (s) => {
    const l = window.getSelection();
    (l == null ? void 0 : l.type) === "Range" && l.toString().length > 0 && s.currentTarget.contains(
      l.getRangeAt(0).commonAncestorContainer
    ) || a == null || a();
  }, D = (s) => {
    s.key !== "Enter" && s.key !== " " || (s.preventDefault(), a == null || a());
  };
  return /* @__PURE__ */ r("div", { className: x, children: [
    /* @__PURE__ */ t(
      "div",
      {
        className: e["thread-list-item__main"],
        role: a ? "button" : void 0,
        tabIndex: a ? 0 : void 0,
        onClick: a ? B : void 0,
        onKeyDown: a ? D : void 0,
        "aria-current": i ? !0 : void 0,
        children: /* @__PURE__ */ t("div", { className: e["thread-list-item__thread"], children: /* @__PURE__ */ r("div", { className: e["thread-list-item__container"], children: [
          /* @__PURE__ */ r("div", { className: e["thread-list-item__post-content"], children: [
            /* @__PURE__ */ r("div", { className: e["thread-list-item__gutter"], children: [
              _ && n === "unread" && /* @__PURE__ */ t(
                "span",
                {
                  className: e["thread-list-item__unread-gutter"],
                  "aria-hidden": !0,
                  children: /* @__PURE__ */ t(
                    S,
                    {
                      className: e["thread-list-item__unread-badge"],
                      context: "icon-button"
                    }
                  )
                }
              ),
              _ && n === "mention" && /* @__PURE__ */ t(
                "span",
                {
                  className: e["thread-list-item__mention-gutter"],
                  "aria-hidden": !0,
                  children: /* @__PURE__ */ t(
                    P,
                    {
                      count: o,
                      location: "channel",
                      size: "medium"
                    }
                  )
                }
              )
            ] }),
            /* @__PURE__ */ t("div", { className: e["thread-list-item__post-body"], children: /* @__PURE__ */ r("div", { className: e["thread-list-item__post-body-content"], children: [
              /* @__PURE__ */ r("div", { className: e["thread-list-item__name-row"], children: [
                /* @__PURE__ */ r("div", { className: e["thread-list-item__name-group"], children: [
                  /* @__PURE__ */ t("span", { className: e["thread-list-item__author"], children: u }),
                  /* @__PURE__ */ t(z, { casing: "all-caps", label: N }),
                  p && /* @__PURE__ */ t(
                    "span",
                    {
                      className: e["thread-list-item__status-hint"],
                      children: p
                    }
                  )
                ] }),
                /* @__PURE__ */ t("span", { className: e["thread-list-item__timestamp"], children: v })
              ] }),
              m != null && /* @__PURE__ */ t("div", { className: e["thread-list-item__title-row"], children: /* @__PURE__ */ t("p", { className: e["thread-list-item__title"], children: m }) }),
              /* @__PURE__ */ t("p", { className: e["thread-list-item__preview"], children: f })
            ] }) })
          ] }),
          /* @__PURE__ */ t("div", { className: e["thread-list-item__replies"], children: /* @__PURE__ */ r("div", { className: e["thread-list-item__replies-inner"], children: [
            R && /* @__PURE__ */ t(
              L,
              {
                avatars: h,
                className: e["thread-list-item__avatar-group"],
                max: 3,
                size: "20"
              }
            ),
            /* @__PURE__ */ t("span", { className: e["thread-list-item__reply-count"], children: b })
          ] }) })
        ] }) })
      }
    ),
    c && /* @__PURE__ */ t("div", { className: e["thread-list-item__actions"], children: /* @__PURE__ */ t("span", { className: e["thread-list-item__menu-button"], children: /* @__PURE__ */ t(
      j,
      {
        "aria-label": T,
        icon: /* @__PURE__ */ t(M, { size: "16", glyph: /* @__PURE__ */ t(E, {}) }),
        padding: "compact",
        size: "small",
        style: "default",
        type: "button",
        onClick: (s) => {
          s.stopPropagation(), c(s);
        }
      }
    ) }) })
  ] });
}
export {
  X as default
};
//# sourceMappingURL=ThreadListItem.js.map
