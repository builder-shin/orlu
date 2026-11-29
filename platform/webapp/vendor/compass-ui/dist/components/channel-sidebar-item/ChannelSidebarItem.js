import { jsxs as r, jsx as e } from "react/jsx-runtime";
import __w from "@orlu/compass-icons/components/globe.js";const w=__w&&__w.default?__w.default:__w;
import __P from "@orlu/compass-icons/components/lock-outline.js";const P=__P&&__P.default?__P.default:__P;
import __S from "@orlu/compass-icons/components/message-text-outline.js";const S=__S&&__S.default?__S.default:__S;
import __T from "@orlu/compass-icons/components/send-outline.js";const T=__T&&__T.default?__T.default:__T;
import __A from "@orlu/compass-icons/components/chart-line.js";const A=__A&&__A.default?__A.default:__A;
import __F from "@orlu/compass-icons/components/circle-multiple-outline.js";const F=__F&&__F.default?__F.default:__F;
import __G from "@orlu/compass-icons/components/phone-in-talk.js";const G=__G&&__G.default?__G.default:__G;
import __H from "@orlu/compass-icons/components/dots-vertical.js";const H=__H&&__H.default?__H.default:__H;
import __U from "@orlu/compass-icons/components/dialpad.js";const U=__U&&__U.default?__U.default:__U;
import q from "../user-avatar/UserAvatar.js";
import J from "../mention-badge/MentionBadge.js";
import K from "../icon/Icon.js";
import L from "../icon-button/IconButton.js";
import a from "./ChannelSidebarItem.module.scss.js";
const Q = (s) => `${s} mention${s === 1 ? "" : "s"}`;
function R({
  leadingVisual: s,
  memberCount: c,
  avatarSrc: n,
  showAvatarStatus: t
}) {
  switch (s) {
    case "private":
      return /* @__PURE__ */ e(P, { size: 16 });
    case "group-message":
      return /* @__PURE__ */ e("div", { className: a["channel-sidebar-item__group-icon"], children: c ?? 2 });
    case "direct-message":
      return /* @__PURE__ */ e(
        q,
        {
          src: n ?? "",
          alt: "",
          size: "20",
          status: !!t
        }
      );
    case "drafts":
      return /* @__PURE__ */ e(T, { size: 16 });
    case "insights":
      return /* @__PURE__ */ e(A, { size: 16 });
    case "threads":
      return /* @__PURE__ */ e(S, { size: 16 });
    case "dial-pad":
      return /* @__PURE__ */ e(U, { size: 16 });
    case "public":
    default:
      return /* @__PURE__ */ e(w, { size: 16 });
  }
}
function oe({
  className: s,
  name: c,
  hideLeadingVisual: n = !1,
  leadingVisual: t = "public",
  status: m = "read",
  active: o = !1,
  muted: _ = !1,
  callActive: N = !1,
  sharedChannel: v = !1,
  mentionCount: d,
  memberCount: I,
  avatarSrc: g,
  showAvatarStatus: z = !1,
  customStatusEmoji: h,
  onClick: C,
  onMenuClick: l,
  formatMentionLabel: x = Q,
  unreadLabel: y = "unread",
  menuLabel: B = "Channel options"
}) {
  const p = !n && t === "direct-message", u = !n && t === "drafts", i = u && m === "unread" ? "read" : m, D = i === "mention", O = !n && ["public", "private", "group-message", "direct-message"].includes(
    t
  ), j = [
    a["channel-sidebar-item"],
    n ? a["channel-sidebar-item--text-only"] : "",
    o ? a["channel-sidebar-item--active"] : "",
    _ ? a["channel-sidebar-item--muted"] : "",
    a[`channel-sidebar-item--status-${i.toLowerCase()}`],
    u ? a["channel-sidebar-item--drafts"] : "",
    s
  ].filter(Boolean).join(" "), M = [
    a["channel-sidebar-item__icon-container"],
    p ? a["channel-sidebar-item__icon-container--dm"] : ""
  ].filter(Boolean).join(" "), $ = a["channel-sidebar-item__right"], f = i === "mention" ? x(d ?? 1) : i === "unread" ? y : void 0;
  return /* @__PURE__ */ r("div", { className: j, children: [
    o && /* @__PURE__ */ e("div", { className: a["channel-sidebar-item__active-border"] }),
    /* @__PURE__ */ r(
      "button",
      {
        type: "button",
        className: a["channel-sidebar-item__left"],
        onClick: C,
        "aria-current": o ? !0 : void 0,
        children: [
          !n && /* @__PURE__ */ e("div", { className: M, "aria-hidden": !0, children: /* @__PURE__ */ e(
            R,
            {
              leadingVisual: t,
              memberCount: I,
              avatarSrc: g,
              showAvatarStatus: z
            }
          ) }),
          /* @__PURE__ */ r("div", { className: a["channel-sidebar-item__content"], children: [
            /* @__PURE__ */ e("span", { className: a["channel-sidebar-item__name"], children: c }),
            f && /* @__PURE__ */ e("span", { className: a["channel-sidebar-item__status-hint"], children: f }),
            v && /* @__PURE__ */ e(
              "span",
              {
                className: a["channel-sidebar-item__shared-icon"],
                "aria-hidden": !0,
                children: /* @__PURE__ */ e(F, { size: 12 })
              }
            ),
            p && h && /* @__PURE__ */ e(
              "span",
              {
                className: a["channel-sidebar-item__custom-status"],
                "aria-hidden": !0,
                children: h
              }
            )
          ] })
        ]
      }
    ),
    /* @__PURE__ */ r("div", { className: $, children: [
      N && /* @__PURE__ */ e("div", { className: a["channel-sidebar-item__call"], "aria-hidden": !0, children: /* @__PURE__ */ e(G, { size: 12 }) }),
      D && /* @__PURE__ */ e(
        "span",
        {
          className: a["channel-sidebar-item__mention-badge"],
          "aria-hidden": !0,
          children: /* @__PURE__ */ e(
            J,
            {
              count: d ?? 1,
              location: "sidebar",
              size: "medium"
            }
          )
        }
      ),
      O && /* @__PURE__ */ e("span", { className: a["channel-sidebar-item__menu-button"], children: /* @__PURE__ */ e(
        L,
        {
          className: a["channel-sidebar-item__menu-icon"],
          size: "x-small",
          style: "inverted",
          icon: /* @__PURE__ */ e(K, { glyph: /* @__PURE__ */ e(H, {}) }),
          "aria-label": B,
          onClick: (b) => {
            b.stopPropagation(), l == null || l(b);
          }
        }
      ) })
    ] })
  ] });
}
export {
  oe as default
};
//# sourceMappingURL=ChannelSidebarItem.js.map
