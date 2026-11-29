import { jsxs as n, jsx as o, Fragment as ae } from "react/jsx-runtime";
import { useState as c, useRef as _, useId as te, useEffect as ce } from "react";
import __pe from "@orlu/compass-icons/components/close.js";const pe=__pe&&__pe.default?__pe.default:__pe;
import me from "../button/Button.js";
import de from "../emoji/Emoji.js";
import j from "../emoji-button/EmojiButton.js";
import ue from "../empty-state/EmptyState.js";
import M from "../icon/Icon.js";
import x from "../icon-button/IconButton.js";
import L from "../menu-group-heading/MenuGroupHeading.js";
import ve from "../scrollbar/Scrollbar.js";
import he from "../search-input/SearchInput.js";
import fe from "../../illustrations/search.svg.js";
import i from "./EmojiPopover.module.scss.js";
const _e = (s) => s === 0 ? "Default skin tone" : `Skin tone ${s}`, O = ["🖐️", "🖐🏻", "🖐🏼", "🖐🏽", "🖐🏾", "🖐🏿"], je = [
  "",
  "🏻",
  "🏼",
  "🏽",
  "🏾",
  "🏿"
], ke = /* @__PURE__ */ new Set([
  "👋",
  "🤚",
  "✋",
  "🖐️",
  "🖖",
  "👌",
  "🤌",
  "🤏",
  "✌️",
  "🤞",
  "🫰",
  "🤟",
  "🤘",
  "🤙",
  "👈",
  "👉",
  "👆",
  "👇",
  "☝️",
  "🫵",
  "👍",
  "👎",
  "✊",
  "👊",
  "🤛",
  "🤜",
  "👏",
  "🙌",
  "🫶",
  "👐",
  "🤲",
  "🙏",
  "💅",
  "🤳",
  "💪",
  "🦵",
  "🦶",
  "👂",
  "🦻",
  "👃"
]);
function ge(s, l) {
  return !l || !ke.has(s) ? s : s.replace("️", "") + l;
}
function Oe({
  className: s = "",
  categories: l,
  shortcodes: m = {},
  defaultQuery: P = "",
  autoFocus: k = !1,
  onEmojiSelect: d,
  onSearch: u,
  onCustomEmojiClick: g,
  customEmojiLabel: D = "Custom emoji",
  searchPlaceholder: F = "Search emojis",
  searchClearLabel: H,
  searchResultsLabel: $ = "Search Results",
  emptyTitle: A = "No emojis found",
  emptyDescription: K = "Try a different search term.",
  previewHintLabel: Q = "Select an Emoji",
  skinToneButtonLabel: q = "Select skin tone",
  skinToneLabel: G = "Skin tone",
  formatSkinToneLabel: V = _e,
  closeSkinTonePickerLabel: J = "Close skin tone picker"
}) {
  var R;
  const [a, U] = c(P), [W, X] = c(
    ((R = l[0]) == null ? void 0 : R.id) ?? ""
  ), [N, y] = c(null), [Y, I] = c(null), [v, Z] = c(0), [t, h] = c(!1), S = _(null), b = `${te()}-skin-tone-picker`, ee = je[v], C = _(null), w = _({});
  ce(() => {
    var e;
    k && ((e = S.current) == null || e.focus());
  }, [k]);
  const B = (e) => {
    U(e), u == null || u(e);
  }, oe = [...new Set(l.flatMap((e) => e.emojis))], T = a ? oe.filter((e) => (m[e] ?? "").includes(a.toLowerCase()) || e === a) : [], f = a ? T.length > 0 ? "search-results" : "empty" : "default";
  function ie(e) {
    return m[e] ? `:${m[e]}:` : e;
  }
  function re(e) {
    const r = w.current[e], p = C.current;
    if (!r || !p) return;
    const le = r.getBoundingClientRect().top - p.getBoundingClientRect().top + p.scrollTop;
    p.scrollTo({ top: le, behavior: "smooth" });
  }
  const ne = [i["emoji-popover"], s].filter(Boolean).join(" "), se = {
    "aria-label": "",
    width: "80px",
    height: "60px",
    children: /* @__PURE__ */ o(fe, {})
  }, E = (e) => {
    const r = ge(e, ee);
    return /* @__PURE__ */ o(
      j,
      {
        emoji: r,
        size: "medium",
        padding: "compact",
        "aria-label": r,
        onMouseEnter: () => {
          y(r), I(e);
        },
        onMouseLeave: () => {
          y(null), I(null);
        },
        onClick: () => d == null ? void 0 : d(r)
      },
      e
    );
  }, z = () => f === "empty" ? /* @__PURE__ */ o(
    ue,
    {
      illustration: se,
      title: A,
      description: K
    }
  ) : f === "search-results" ? /* @__PURE__ */ o("div", { className: i["emoji-popover__emoji-list"], children: /* @__PURE__ */ n("div", { className: i["emoji-popover__group"], children: [
    /* @__PURE__ */ o(L, { label: $ }),
    /* @__PURE__ */ o("div", { className: i["emoji-popover__emoji-row"], children: T.map(E) })
  ] }) }) : /* @__PURE__ */ o("div", { className: i["emoji-popover__emoji-list"], children: l.map((e) => /* @__PURE__ */ n(
    "div",
    {
      ref: (r) => {
        w.current[e.id] = r;
      },
      className: i["emoji-popover__group"],
      children: [
        /* @__PURE__ */ o(L, { label: e.label }),
        /* @__PURE__ */ o(
          "div",
          {
            className: [
              i["emoji-popover__emoji-row"],
              e.wrap === !1 ? i["emoji-popover__emoji-row--nowrap"] : ""
            ].filter(Boolean).join(" "),
            children: e.emojis.map(E)
          }
        )
      ]
    },
    e.id
  )) });
  return /* @__PURE__ */ n("div", { className: ne, children: [
    /* @__PURE__ */ n("div", { className: i["emoji-popover__header"], children: [
      /* @__PURE__ */ n("div", { className: i["emoji-popover__header-panels"], children: [
        /* @__PURE__ */ o(
          "div",
          {
            className: [
              i["emoji-popover__header-main"],
              t ? i["emoji-popover__header-main--hidden"] : ""
            ].filter(Boolean).join(" "),
            inert: t,
            "aria-hidden": t || void 0,
            children: /* @__PURE__ */ n("div", { className: i["emoji-popover__search-row"], children: [
              /* @__PURE__ */ o(
                he,
                {
                  ref: S,
                  placeholder: F,
                  size: "small",
                  className: i["emoji-popover__search-input"],
                  value: a,
                  onChange: (e) => B(e.target.value),
                  onClear: () => B(""),
                  clearLabel: H
                }
              ),
              !a && /* @__PURE__ */ o(
                j,
                {
                  emoji: O[v],
                  size: "small",
                  "aria-label": q,
                  "aria-expanded": t,
                  "aria-controls": b,
                  onClick: () => h(!0)
                }
              )
            ] })
          }
        ),
        /* @__PURE__ */ n(
          "div",
          {
            id: b,
            className: [
              i["emoji-popover__skin-tone-picker"],
              t ? i["emoji-popover__skin-tone-picker--visible"] : ""
            ].filter(Boolean).join(" "),
            inert: !t,
            "aria-hidden": !t || void 0,
            children: [
              /* @__PURE__ */ o("span", { className: i["emoji-popover__skin-tone-label"], children: G }),
              /* @__PURE__ */ o("div", { className: i["emoji-popover__skin-tone-options"], children: O.map((e, r) => /* @__PURE__ */ o(
                j,
                {
                  emoji: e,
                  size: "small",
                  toggled: v === r,
                  "aria-label": V(r),
                  onClick: () => {
                    Z(r), h(!1);
                  }
                },
                r
              )) }),
              /* @__PURE__ */ o(
                x,
                {
                  size: "small",
                  padding: "compact",
                  icon: /* @__PURE__ */ o(M, { glyph: /* @__PURE__ */ o(pe, {}), size: "16" }),
                  "aria-label": J,
                  onClick: () => h(!1)
                }
              )
            ]
          }
        )
      ] }),
      !a && /* @__PURE__ */ o("div", { className: i["emoji-popover__categories"], children: l.map((e) => /* @__PURE__ */ o(
        x,
        {
          size: "small",
          padding: "compact",
          icon: /* @__PURE__ */ o(M, { glyph: /* @__PURE__ */ o(e.icon, {}), size: "16" }),
          "aria-label": e.label,
          active: W === e.id,
          onClick: () => {
            X(e.id), re(e.id);
          }
        },
        e.id
      )) })
    ] }),
    /* @__PURE__ */ o("div", { className: i["emoji-popover__scroll-view"], children: f === "empty" ? z() : /* @__PURE__ */ o(ve, { alwaysVisible: !0, ref: C, children: z() }) }),
    /* @__PURE__ */ n("div", { className: i["emoji-popover__footer"], children: [
      /* @__PURE__ */ o("div", { className: i["emoji-popover__footer-preview"], children: N ? /* @__PURE__ */ n(ae, { children: [
        /* @__PURE__ */ o(de, { emoji: N, size: "32" }),
        /* @__PURE__ */ o("span", { className: i["emoji-popover__footer-shortcode"], children: ie(Y ?? "") })
      ] }) : /* @__PURE__ */ o("span", { className: i["emoji-popover__footer-hint"], children: Q }) }),
      g && /* @__PURE__ */ o(me, { emphasis: "tertiary", size: "small", onClick: g, children: D })
    ] })
  ] });
}
export {
  Oe as default
};
//# sourceMappingURL=EmojiPopover.js.map
