import { jsxs as o, Fragment as l, jsx as a } from "react/jsx-runtime";
import t from "../emoji/Emoji.js";
import i from "../icon-button/IconButton.js";
import e from "../icon/Icon.js";
import __H from "@orlu/compass-icons/components/emoticon-plus-outline.js";const H=__H&&__H.default?__H.default:__H;
import __r from "@orlu/compass-icons/components/dots-horizontal.js";const r=__r&&__r.default?__r.default:__r;
import __g from "@orlu/compass-icons/components/bookmark-outline.js";const g=__g&&__g.default?__g.default:__g;
import __J from "@orlu/compass-icons/components/creation-outline.js";const J=__J&&__J.default?__J.default:__J;
import __N from "@orlu/compass-icons/components/apps.js";const N=__N&&__N.default?__N.default:__N;
import __h from "@orlu/compass-icons/components/reply-outline.js";const h=__h&&__h.default?__h.default:__h;
import z from "./MessageActions.module.scss.js";
function V({
  type: s = "center-channel",
  visible: u = !0,
  collapsedReplyThreads: b = !0,
  quickReactions: f = !0,
  className: y = "",
  toolbarLabel: I = "Message actions",
  reactThumbsUpLabel: j = "React with thumbs up",
  reactRaisedHandsLabel: R = "React with raised hands",
  reactOkHandLabel: O = "React with OK hand",
  addReactionLabel: w = "Add reaction",
  moreActionsLabel: n = "More actions",
  saveLabel: m = "Save message",
  aiActionsLabel: C = "AI actions",
  pluginActionsLabel: k = "Plugin actions",
  replyLabel: p = "Reply in thread",
  jumpLabel: x = "Jump",
  jumpAriaLabel: B = "Jump to message",
  ...M
}) {
  if (!u) return null;
  const d = s === "center-channel", S = s === "rhs", c = s === "search-results", A = f && b, E = [z["message-actions"], y].filter(Boolean).join(" ");
  return /* @__PURE__ */ o(
    "div",
    {
      className: E,
      role: "toolbar",
      "aria-label": I,
      ...M,
      children: [
        A && !c && /* @__PURE__ */ o(l, { children: [
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": j,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(t, { emoji: "👍", size: "16" })
            }
          ),
          d && /* @__PURE__ */ o(l, { children: [
            /* @__PURE__ */ a(
              i,
              {
                "aria-label": R,
                size: "small",
                padding: "compact",
                icon: /* @__PURE__ */ a(t, { emoji: "🙌", size: "16" })
              }
            ),
            /* @__PURE__ */ a(
              i,
              {
                "aria-label": O,
                size: "small",
                padding: "compact",
                icon: /* @__PURE__ */ a(t, { emoji: "👌", size: "16" })
              }
            )
          ] }),
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": w,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(H, {}) })
            }
          )
        ] }),
        c && /* @__PURE__ */ a(
          i,
          {
            "aria-label": n,
            size: "small",
            padding: "compact",
            icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(r, {}) })
          }
        ),
        d && /* @__PURE__ */ o(l, { children: [
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": m,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(g, {}) })
            }
          ),
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": C,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(J, {}) })
            }
          ),
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": k,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(N, {}) })
            }
          ),
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": p,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(h, {}) })
            }
          ),
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": n,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(r, {}) })
            }
          )
        ] }),
        S && /* @__PURE__ */ a(
          i,
          {
            "aria-label": n,
            size: "small",
            padding: "compact",
            icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(r, {}) })
          }
        ),
        c && /* @__PURE__ */ o(l, { children: [
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": m,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(g, {}) })
            }
          ),
          /* @__PURE__ */ a(
            i,
            {
              "aria-label": p,
              size: "small",
              padding: "compact",
              icon: /* @__PURE__ */ a(e, { size: "16", glyph: /* @__PURE__ */ a(h, {}) })
            }
          ),
          /* @__PURE__ */ a(
            "button",
            {
              type: "button",
              className: z["message-actions__jump"],
              "aria-label": B,
              children: x
            }
          )
        ] })
      ]
    }
  );
}
export {
  V as default
};
//# sourceMappingURL=MessageActions.js.map
