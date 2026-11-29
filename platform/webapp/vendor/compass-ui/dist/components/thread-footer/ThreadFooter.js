import { jsx as r, jsxs as n } from "react/jsx-runtime";
import m from "../button/Button.js";
import $ from "../icon/Icon.js";
import __w from "@orlu/compass-icons/components/reply-outline.js";const w=__w&&__w.default?__w.default:__w;
import I from "../mention-badge/MentionBadge.js";
import U from "../user-avatar-group/UserAvatarGroup.js";
import e from "./ThreadFooter.module.scss.js";
const c = (a) => `${a} ${a === 1 ? "reply" : "replies"}`, g = (a) => `${a} mention${a === 1 ? "" : "s"}`;
function O({
  replyCount: a = 3,
  avatars: s = [],
  badge: o = "none",
  mentionCount: l = 1,
  following: t = !1,
  lastReplyTime: i,
  onReply: f,
  onFollowToggle: _,
  hovered: d = !1,
  className: p = "",
  formatReplyCount: u = c,
  formatReplyLabel: N = c,
  formatMentionLabel: v = g,
  unreadLabel: y = "Unread replies",
  followLabel: b = "Follow",
  followingLabel: x = "Following",
  followAriaLabel: F = "Follow thread",
  unfollowAriaLabel: j = "Unfollow thread",
  ...z
}) {
  const B = [
    e["thread-footer"],
    t ? e["thread-footer--following"] : "",
    d ? e["thread-footer--hovered"] : "",
    p
  ].filter(Boolean).join(" "), h = o === "mention" ? v(l) : o === "unread" ? y : void 0;
  return /* @__PURE__ */ r("div", { className: B, ...z, children: /* @__PURE__ */ n("div", { className: e["thread-footer__inner"], children: [
    /* @__PURE__ */ n("div", { className: e["thread-footer__avatars-group"], children: [
      h && /* @__PURE__ */ r("span", { className: e["thread-footer__status-hint"], children: h }),
      (o === "unread" || o === "mention") && /* @__PURE__ */ n(
        "div",
        {
          className: e["thread-footer__badge-container"],
          "aria-hidden": !0,
          children: [
            o === "unread" && /* @__PURE__ */ r("span", { className: e["thread-footer__unread-dot"] }),
            o === "mention" && /* @__PURE__ */ r("span", { className: e["thread-footer__mention-badge"], children: /* @__PURE__ */ r(
              I,
              {
                count: l,
                location: "channel",
                size: "medium"
              }
            ) })
          ]
        }
      ),
      s.length > 0 && /* @__PURE__ */ r(U, { avatars: s, max: 3, size: "20" })
    ] }),
    /* @__PURE__ */ n("div", { className: e["thread-footer__buttons"], children: [
      /* @__PURE__ */ r(
        m,
        {
          emphasis: "quaternary",
          size: "x-small",
          className: [
            e["thread-footer__reply-btn"],
            d ? e["thread-footer__reply-btn--hovered"] : ""
          ].filter(Boolean).join(" "),
          onClick: f,
          "aria-label": N(a),
          leadingIcon: /* @__PURE__ */ r($, { size: "12", glyph: /* @__PURE__ */ r(w, {}) }),
          children: /* @__PURE__ */ r("span", { className: e["thread-footer__btn-label"], children: u(a) })
        }
      ),
      /* @__PURE__ */ r("div", { className: e["thread-footer__divider"], "aria-hidden": !0 }),
      /* @__PURE__ */ r(
        m,
        {
          emphasis: "quaternary",
          size: "x-small",
          className: [
            e["thread-footer__follow-btn"],
            t ? e["thread-footer__follow-btn--following"] : ""
          ].filter(Boolean).join(" "),
          onClick: _,
          "aria-pressed": t,
          "aria-label": t ? j : F,
          children: t ? x : b
        }
      ),
      t && i && /* @__PURE__ */ n("div", { className: e["thread-footer__last-reply-group"], children: [
        /* @__PURE__ */ r("div", { className: e["thread-footer__divider"], "aria-hidden": !0 }),
        /* @__PURE__ */ r("span", { className: e["thread-footer__last-reply"], children: i })
      ] })
    ] })
  ] }) });
}
export {
  O as default
};
//# sourceMappingURL=ThreadFooter.js.map
