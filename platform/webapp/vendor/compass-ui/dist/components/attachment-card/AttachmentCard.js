import { jsxs as t, Fragment as m, jsx as a } from "react/jsx-runtime";
import __D from "@orlu/compass-icons/components/close.js";const D=__D&&__D.default?__D.default:__D;
import __U from "@orlu/compass-icons/components/dots-vertical.js";const U=__U&&__U.default?__U.default:__U;
import __j from "@orlu/compass-icons/components/download-outline.js";const j=__j&&__j.default?__j.default:__j;
import __A from "@orlu/compass-icons/components/file-audio-outline-large.js";const A=__A&&__A.default?__A.default:__A;
import __B from "@orlu/compass-icons/components/file-code-outline-large.js";const B=__B&&__B.default?__B.default:__B;
import __M from "@orlu/compass-icons/components/file-excel-outline-large.js";const M=__M&&__M.default?__M.default:__M;
import __F from "@orlu/compass-icons/components/file-generic-outline-large.js";const F=__F&&__F.default?__F.default:__F;
import __R from "@orlu/compass-icons/components/file-image-outline-large.js";const R=__R&&__R.default?__R.default:__R;
import __V from "@orlu/compass-icons/components/file-patch-outline-large.js";const V=__V&&__V.default?__V.default:__V;
import __Y from "@orlu/compass-icons/components/file-pdf-outline-large.js";const Y=__Y&&__Y.default?__Y.default:__Y;
import __G from "@orlu/compass-icons/components/file-powerpoint-outline-large.js";const G=__G&&__G.default?__G.default:__G;
import __W from "@orlu/compass-icons/components/file-text-outline-large.js";const W=__W&&__W.default?__W.default:__W;
import __Z from "@orlu/compass-icons/components/file-video-outline-large.js";const Z=__Z&&__Z.default?__Z.default:__Z;
import __q from "@orlu/compass-icons/components/file-word-outline-large.js";const q=__q&&__q.default?__q.default:__q;
import __H from "@orlu/compass-icons/components/file-zip-outline-large.js";const H=__H&&__H.default?__H.default:__H;
import r from "../icon/Icon.js";
import d from "../icon-button/IconButton.js";
import J from "../tag/Tag.js";
import e from "./AttachmentCard.module.scss.js";
const K = (i) => `Uploading… (${i}%)`, Q = (i) => `Open ${i}`, S = {
  audio: A,
  code: B,
  excel: M,
  generic: F,
  "image-icon": R,
  patch: V,
  pdf: Y,
  powerpoint: G,
  text: W,
  video: Z,
  word: q,
  zip: H
}, X = {
  audio: "var(--attachment-blue)",
  code: void 0,
  excel: "var(--attachment-green)",
  generic: void 0,
  "image-icon": "var(--attachment-blue)",
  patch: void 0,
  pdf: "var(--attachment-red)",
  powerpoint: "var(--attachment-orange)",
  text: void 0,
  video: "var(--attachment-blue)",
  word: "var(--attachment-blue)",
  zip: void 0
};
function Ia({
  className: i = "",
  fileName: s,
  fileMeta: h,
  fileType: n = "generic",
  state: o = "default",
  progress: p = 0,
  thumbnailSrc: u,
  channelTag: _,
  dateTimeStamp: g,
  onOpen: f,
  onRemove: b,
  onDownload: L,
  onMore: N,
  formatUploadingLabel: O = K,
  formatOpenLabel: C = Q,
  cancelUploadLabel: x = "Cancel upload",
  removeLabel: z = "Remove attachment",
  moreLabel: w = "More options",
  downloadLabel: y = "Download"
}) {
  const c = o === "uploading", $ = o === "uploaded", l = o === "default", E = l ? "" : e[`attachment-card--${o}`], P = [e["attachment-card"], E, i].filter(Boolean).join(" "), k = n !== "image-thumbnail" ? S[n] : F, v = n !== "image-thumbnail" ? X[n] : void 0, I = /* @__PURE__ */ t(m, { children: [
    n === "image-thumbnail" && u ? /* @__PURE__ */ a(
      "img",
      {
        src: u,
        alt: "",
        className: e["attachment-card__thumbnail"]
      }
    ) : /* @__PURE__ */ a(
      "div",
      {
        className: e["attachment-card__icon"],
        style: v ? { color: v } : void 0,
        children: /* @__PURE__ */ a(r, { glyph: /* @__PURE__ */ a(k, { size: 40 }), size: "40" })
      }
    ),
    /* @__PURE__ */ t("div", { className: e["attachment-card__text"], children: [
      /* @__PURE__ */ a("span", { className: e["attachment-card__filename"], children: s }),
      /* @__PURE__ */ a("div", { className: e["attachment-card__secondary-details"], children: c ? /* @__PURE__ */ a("span", { className: e["attachment-card__uploading-text"], children: O(p) }) : /* @__PURE__ */ t(m, { children: [
        _ && /* @__PURE__ */ a(J, { label: _ }),
        h && /* @__PURE__ */ t("div", { className: e["attachment-card__details"], children: [
          /* @__PURE__ */ a("span", { children: h }),
          g && /* @__PURE__ */ t("span", { className: e["attachment-card__datetime"], children: [
            /* @__PURE__ */ a("span", { children: "•" }),
            /* @__PURE__ */ a("span", { children: g })
          ] })
        ] })
      ] }) })
    ] })
  ] });
  return /* @__PURE__ */ t("div", { className: P, children: [
    /* @__PURE__ */ a("div", { className: e["attachment-card__container"], children: /* @__PURE__ */ t("div", { className: e["attachment-card__inner"], children: [
      l && f ? /* @__PURE__ */ a(
        "button",
        {
          type: "button",
          className: `${e["attachment-card__left"]} ${e["attachment-card__open"]}`,
          onClick: f,
          "aria-label": C(s),
          children: I
        }
      ) : /* @__PURE__ */ a("div", { className: e["attachment-card__left"], children: I }),
      /* @__PURE__ */ a("div", { className: e["attachment-card__right"], children: /* @__PURE__ */ t("div", { className: e["attachment-card__actions"], children: [
        ($ || c) && /* @__PURE__ */ a(
          d,
          {
            size: "small",
            icon: /* @__PURE__ */ a(r, { glyph: /* @__PURE__ */ a(D, {}), size: "16" }),
            "aria-label": c ? x : z,
            onClick: b
          }
        ),
        l && /* @__PURE__ */ t(m, { children: [
          /* @__PURE__ */ a(
            d,
            {
              size: "small",
              icon: /* @__PURE__ */ a(r, { glyph: /* @__PURE__ */ a(U, {}), size: "16" }),
              "aria-label": w,
              onClick: N
            }
          ),
          /* @__PURE__ */ a(
            d,
            {
              size: "small",
              icon: /* @__PURE__ */ a(r, { glyph: /* @__PURE__ */ a(j, {}), size: "16" }),
              "aria-label": y,
              onClick: L
            }
          )
        ] })
      ] }) })
    ] }) }),
    c && /* @__PURE__ */ a("div", { className: e["attachment-card__progress-bar"], children: /* @__PURE__ */ a(
      "div",
      {
        className: e["attachment-card__progress-fill"],
        style: { width: `${Math.min(100, Math.max(0, p))}%` }
      }
    ) })
  ] });
}
export {
  Ia as default
};
//# sourceMappingURL=AttachmentCard.js.map
