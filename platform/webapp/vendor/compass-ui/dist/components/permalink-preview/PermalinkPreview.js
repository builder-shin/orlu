import { jsxs as r, Fragment as v, jsx as i } from "react/jsx-runtime";
import { useState as l, useRef as T, useEffect as j } from "react";
import z from "../user-avatar/UserAvatar.js";
import B from "../message-header/MessageHeader.js";
import E from "../icon/Icon.js";
import P from "../icon-button/IconButton.js";
import __M from "@orlu/compass-icons/components/close.js";const M=__M&&__M.default?__M.default:__M;
import e from "./PermalinkPreview.module.scss.js";
const O = 100;
function D({
  authorName: n = "Leonard Riley",
  avatarSrc: u,
  timestamp: _ = "10:43 AM",
  messageText: f = "At eu sed tristique gravida et fames vel pellentesque. Urna phasellus integer eu tempor mauris amet sagittis. Mollis risus mi felis magna.",
  children: h,
  originalChannel: w = "~Desktop App",
  originalChannelLabel: k,
  onDismiss: o,
  dismissLabel: g = "Remove permalink preview",
  showMoreLabel: N = "Show more",
  showLessLabel: y = "Show less",
  className: b = ""
}) {
  const [t, x] = l(!1), [p, C] = l(!1), [H, I] = l(0), m = T(null);
  j(() => {
    const s = m.current;
    if (!s) return;
    const a = () => {
      const d = s.scrollHeight;
      I(d), C(d > O);
    };
    a();
    const c = new ResizeObserver(a);
    return c.observe(s), () => c.disconnect();
  }, []);
  const R = [e["permalink-preview"], b].filter(Boolean).join(" "), A = [
    e["permalink-preview__body-clip"],
    p ? e["permalink-preview__body-clip--truncated"] : "",
    t ? e["permalink-preview__body-clip--expanded"] : ""
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ r("div", { className: R, children: [
    o != null && /* @__PURE__ */ r(v, { children: [
      /* @__PURE__ */ i(
        "div",
        {
          className: e["permalink-preview__dismiss-bridge"],
          "aria-hidden": !0
        }
      ),
      /* @__PURE__ */ i(
        P,
        {
          className: e["permalink-preview__dismiss"],
          size: "x-small",
          padding: "compact",
          "aria-label": g,
          icon: /* @__PURE__ */ i(E, { size: "12", glyph: /* @__PURE__ */ i(M, {}) }),
          onClick: o
        }
      )
    ] }),
    /* @__PURE__ */ r("div", { className: e["permalink-preview__card"], children: [
      /* @__PURE__ */ r("div", { className: e["permalink-preview__message"], children: [
        /* @__PURE__ */ r("div", { className: e["permalink-preview__header"], children: [
          /* @__PURE__ */ i(z, { src: u, alt: n, size: "24" }),
          /* @__PURE__ */ i(B, { username: n, timestamp: _ })
        ] }),
        /* @__PURE__ */ r("div", { className: e["permalink-preview__body"], children: [
          /* @__PURE__ */ i(
            "div",
            {
              ref: m,
              className: A,
              style: {
                "--permalink-preview-body-height": `${H}px`
              },
              children: h ?? /* @__PURE__ */ i("p", { className: e["permalink-preview__text"], children: f })
            }
          ),
          p && /* @__PURE__ */ i(
            "button",
            {
              className: e["permalink-preview__show-more"],
              onClick: (s) => {
                s.stopPropagation(), x((a) => !a);
              },
              children: t ? y : N
            }
          )
        ] })
      ] }),
      /* @__PURE__ */ i("p", { className: e["permalink-preview__origin"], children: k ?? /* @__PURE__ */ r(v, { children: [
        "Originally posted in ",
        w
      ] }) })
    ] })
  ] });
}
export {
  D as default
};
//# sourceMappingURL=PermalinkPreview.js.map
