import { jsxs as i, jsx as e, Fragment as v } from "react/jsx-runtime";
import __ie from "@orlu/compass-icons/components/close.js";const ie=__ie&&__ie.default?__ie.default:__ie;
import __re from "@orlu/compass-icons/components/email-outline.js";const re=__re&&__re.default?__re.default:__re;
import __le from "@orlu/compass-icons/components/circle-multiple-outline.js";const le=__le&&__le.default?__le.default:__le;
import __ae from "@orlu/compass-icons/components/github-circle.js";const ae=__ae&&__ae.default?__ae.default:__ae;
import __x from "@orlu/compass-icons/components/mattermost.js";const x=__x&&__x.default?__x.default:__x;
import __pe from "@orlu/compass-icons/components/account-plus-outline.js";const pe=__pe&&__pe.default?__pe.default:__pe;
import __P from "@orlu/compass-icons/components/phone.js";const P=__P&&__P.default?__P.default:__P;
import __ne from "@orlu/compass-icons/components/at.js";const ne=__ne&&__ne.default?__ne.default:__ne;
import __M from "@orlu/compass-icons/components/send-outline.js";const M=__M&&__M.default?__M.default:__M;
import __se from "@orlu/compass-icons/components/pencil-outline.js";const se=__se&&__se.default?__se.default:__se;
import ce from "../button/Button.js";
import m from "../icon-button/IconButton.js";
import te from "../user-avatar/UserAvatar.js";
import me from "../tag/Tag.js";
import r from "../icon/Icon.js";
import o from "./ProfilePopover.module.scss.js";
const fe = (a) => /* @__PURE__ */ i(v, { children: [
  "Local time (",
  a,
  ")"
] }), de = (a) => /* @__PURE__ */ i(v, { children: [
  "Status",
  a ? /* @__PURE__ */ i(v, { children: [
    " (",
    a,
    ")"
  ] }) : ""
] });
function f({ icon: a, children: d, href: n }) {
  const _ = n ? o["profile-popover__meta-link"] : o["profile-popover__meta-text"];
  return /* @__PURE__ */ i("div", { className: o["profile-popover__meta-item"], children: [
    /* @__PURE__ */ e("span", { className: o["profile-popover__meta-icon"], "aria-hidden": !0, children: a }),
    n ? /* @__PURE__ */ e("a", { className: _, href: n, children: d }) : /* @__PURE__ */ e("span", { className: _, children: d })
  ] });
}
function Le({
  user: a = "others",
  avatarSrc: d,
  avatarAlt: n,
  name: _,
  username: A,
  title: y,
  email: h,
  phones: s,
  lastOnline: z,
  jobRole: b,
  localTime: p,
  customStatus: c,
  sharedOrg: u,
  staff: g = !1,
  coreCommitter: k = !1,
  githubHandle: N,
  onClose: C,
  onPrimaryAction: L,
  onMention: $,
  onAddToChannel: F,
  onCall: I,
  onSend: w,
  callButton: D,
  phoneIcon: E,
  state: O = "open",
  onAnimationEnd: S,
  className: G = "",
  closeLabel: U = "Close",
  staffLabel: Y = "Staff",
  coreCommitterLabel: q = "Core Committer",
  formatLocalTimeLabel: J = fe,
  formatStatusLabel: K = de,
  messageLabel: Q = "Message",
  editProfileLabel: R = "Edit profile",
  sendMessageLabel: T = "Send message",
  mentionLabel: V = "Mention user",
  addToChannelLabel: W = "Add to channel",
  callLabel: X = "Call"
}) {
  const t = a === "you", Z = [
    o["profile-popover"],
    O === "closing" ? o["profile-popover--closing"] : "",
    G
  ].filter(Boolean).join(" "), H = !!(s && s.length > 0), B = !!h || H || !!u || g || k || !!N, ee = B || !!p || !!c;
  return /* @__PURE__ */ i("div", { className: Z, onAnimationEnd: S, children: [
    b && /* @__PURE__ */ e("div", { className: o["profile-popover__role-tag"], children: /* @__PURE__ */ e(me, { label: b, casing: "all-caps", size: "x-small" }) }),
    C && /* @__PURE__ */ e(
      m,
      {
        className: o["profile-popover__close"],
        "aria-label": U,
        size: "small",
        padding: "compact",
        icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(ie, {}) }),
        onClick: C
      }
    ),
    /* @__PURE__ */ i("section", { className: o["profile-popover__primary"], children: [
      /* @__PURE__ */ e(te, { src: d, alt: n, size: "120", status: !0 }),
      z && /* @__PURE__ */ e("p", { className: o["profile-popover__last-online"], children: z }),
      /* @__PURE__ */ i("div", { className: o["profile-popover__names"], children: [
        /* @__PURE__ */ e("p", { className: o["profile-popover__name"], children: _ }),
        /* @__PURE__ */ e("p", { className: o["profile-popover__handle"], children: A }),
        y && /* @__PURE__ */ e("p", { className: o["profile-popover__title"], children: y })
      ] })
    ] }),
    ee && /* @__PURE__ */ i("section", { className: o["profile-popover__secondary"], children: [
      B && /* @__PURE__ */ i("div", { className: o["profile-popover__titles"], children: [
        h && /* @__PURE__ */ e(
          f,
          {
            icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(re, {}) }),
            href: `mailto:${h}`,
            children: h
          }
        ),
        s == null ? void 0 : s.map((l, oe) => {
          const j = [l.label, l.sipTrunk].filter(Boolean).join(" • ");
          return /* @__PURE__ */ i(
            "div",
            {
              className: [
                o["profile-popover__meta-item"],
                o["profile-popover__meta-item--stacked"]
              ].join(" "),
              children: [
                /* @__PURE__ */ e(
                  "span",
                  {
                    className: o["profile-popover__meta-icon"],
                    "aria-hidden": !0,
                    children: /* @__PURE__ */ e(
                      r,
                      {
                        size: "16",
                        glyph: l.icon ?? E ?? /* @__PURE__ */ e(P, {})
                      }
                    )
                  }
                ),
                /* @__PURE__ */ i("div", { className: o["profile-popover__phone-body"], children: [
                  j && /* @__PURE__ */ e("span", { className: o["profile-popover__phone-sub"], children: j }),
                  l.onClick ? /* @__PURE__ */ e(
                    "button",
                    {
                      type: "button",
                      className: o["profile-popover__meta-link"],
                      onClick: l.onClick,
                      children: l.number
                    }
                  ) : /* @__PURE__ */ e(
                    "a",
                    {
                      className: o["profile-popover__meta-link"],
                      href: l.href ?? `tel:${l.number}`,
                      children: l.number
                    }
                  )
                ] })
              ]
            },
            `${l.number}-${oe}`
          );
        }),
        u && /* @__PURE__ */ e(
          f,
          {
            icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(le, {}) }),
            children: u
          }
        ),
        g && /* @__PURE__ */ e(f, { icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(x, {}) }), children: Y }),
        k && /* @__PURE__ */ e(f, { icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(x, {}) }), children: q }),
        N && /* @__PURE__ */ e(f, { icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(ae, {}) }), children: N })
      ] }),
      p && /* @__PURE__ */ i("div", { className: o["profile-popover__local-time"], children: [
        /* @__PURE__ */ e("p", { className: o["profile-popover__section-label"], children: J(p.timezone) }),
        /* @__PURE__ */ i("div", { className: o["profile-popover__time"], children: [
          /* @__PURE__ */ e("span", { children: p.time }),
          p.hourDifference && /* @__PURE__ */ i("span", { children: [
            "(",
            p.hourDifference,
            ")"
          ] })
        ] })
      ] }),
      c && /* @__PURE__ */ i("div", { className: o["profile-popover__custom-status"], children: [
        /* @__PURE__ */ e("p", { className: o["profile-popover__section-label"], children: K(c.expiresLabel) }),
        /* @__PURE__ */ i("div", { className: o["profile-popover__status-row"], children: [
          /* @__PURE__ */ e(
            "span",
            {
              className: o["profile-popover__status-emoji"],
              "aria-hidden": !0,
              children: c.emoji
            }
          ),
          /* @__PURE__ */ e("span", { children: c.text })
        ] })
      ] })
    ] }),
    /* @__PURE__ */ i(
      "footer",
      {
        className: [
          o["profile-popover__footer"],
          t ? o["profile-popover__footer--you"] : o["profile-popover__footer--others"]
        ].join(" "),
        children: [
          /* @__PURE__ */ e(
            "div",
            {
              className: [
                o["profile-popover__primary-action"],
                t ? o["profile-popover__primary-action--you"] : o["profile-popover__primary-action--others"]
              ].join(" "),
              children: /* @__PURE__ */ e(
                ce,
                {
                  className: o["profile-popover__primary-button"],
                  size: "small",
                  emphasis: "primary",
                  leadingIcon: t ? /* @__PURE__ */ e(r, { size: "12", glyph: /* @__PURE__ */ e(se, {}) }) : /* @__PURE__ */ e(r, { size: "12", glyph: /* @__PURE__ */ e(M, {}) }),
                  onClick: L,
                  children: t ? R : Q
                }
              )
            }
          ),
          /* @__PURE__ */ e("div", { className: o["profile-popover__secondary-actions"], children: t ? /* @__PURE__ */ e(
            m,
            {
              "aria-label": T,
              size: "small",
              icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(M, {}) }),
              onClick: w
            }
          ) : /* @__PURE__ */ i(v, { children: [
            /* @__PURE__ */ e(
              m,
              {
                "aria-label": V,
                size: "small",
                icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(ne, {}) }),
                onClick: $
              }
            ),
            /* @__PURE__ */ e(
              m,
              {
                "aria-label": W,
                size: "small",
                icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(pe, {}) }),
                onClick: F
              }
            ),
            D ?? (I ? /* @__PURE__ */ e(
              m,
              {
                "aria-label": X,
                size: "small",
                icon: /* @__PURE__ */ e(r, { size: "16", glyph: /* @__PURE__ */ e(P, {}) }),
                onClick: I
              }
            ) : null)
          ] }) })
        ]
      }
    )
  ] });
}
export {
  Le as default
};
//# sourceMappingURL=ProfilePopover.js.map
