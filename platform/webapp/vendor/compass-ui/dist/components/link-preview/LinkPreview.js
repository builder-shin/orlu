import { jsxs as r, Fragment as I, jsx as l } from "react/jsx-runtime";
import b from "../icon/Icon.js";
import x from "../icon-button/IconButton.js";
import j from "../image-preview/ImagePreview.js";
import __C from "@orlu/compass-icons/components/close.js";const C=__C&&__C.default?__C.default:__C;
import e from "./LinkPreview.module.scss.js";
function F({
  siteName: p = "Mattermost.com",
  title: d = "Mattermost: Open-source, high-trust, developer-centric collaboration platform",
  description: v = "Mattermost is a secure, open source platform for communication, collaboration, and workflow orchestration across tools and teams.",
  imageSrc: i,
  imageAlt: n = "",
  imageSize: s = "none",
  imageCollapsed: a = !1,
  onToggleImageCollapse: _,
  onCopyImageLink: w,
  onDownloadImage: k,
  onDismiss: t,
  dismissLabel: h = "Remove link preview",
  imagePreviewLabels: u,
  className: f = ""
}) {
  const c = i != null && s === "none" ? "large" : s, m = c === "small" && i != null, o = c === "large" && i != null, g = [e["link-preview"], f].filter(Boolean).join(" "), N = [
    e["link-preview__card"],
    m ? e["link-preview__card--small-image"] : "",
    o && !a ? e["link-preview__card--large-image"] : "",
    o && a ? e["link-preview__card--collapsed-image"] : ""
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ r("div", { className: g, children: [
    t != null && /* @__PURE__ */ r(I, { children: [
      /* @__PURE__ */ l("div", { className: e["link-preview__dismiss-bridge"], "aria-hidden": !0 }),
      /* @__PURE__ */ l(
        x,
        {
          className: e["link-preview__dismiss"],
          size: "x-small",
          padding: "compact",
          "aria-label": h,
          icon: /* @__PURE__ */ l(b, { size: "12", glyph: /* @__PURE__ */ l(C, {}) }),
          onClick: t
        }
      )
    ] }),
    /* @__PURE__ */ r("div", { className: N, children: [
      /* @__PURE__ */ r("div", { className: e["link-preview__text"], children: [
        /* @__PURE__ */ l("p", { className: e["link-preview__site-name"], children: p }),
        /* @__PURE__ */ l("p", { className: e["link-preview__title"], children: d }),
        /* @__PURE__ */ l("p", { className: e["link-preview__description"], children: v })
      ] }),
      m && /* @__PURE__ */ l("div", { className: e["link-preview__thumbnail"], children: /* @__PURE__ */ l(
        "img",
        {
          src: i,
          alt: n,
          className: e["link-preview__thumbnail-img"]
        }
      ) }),
      o && /* @__PURE__ */ l(
        j,
        {
          ...u,
          className: e["link-preview__image-preview"],
          src: i,
          alt: n,
          collapsed: a,
          onToggleCollapse: _,
          onCopyLink: w,
          onDownload: k
        }
      )
    ] })
  ] });
}
export {
  F as default
};
//# sourceMappingURL=LinkPreview.js.map
