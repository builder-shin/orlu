import { jsxs as a, jsx as e } from "react/jsx-runtime";
import t from "../button/Button.js";
import m from "../icon/Icon.js";
import u from "../illustration/Illustration.js";
import p from "../tag/Tag.js";
import __f from "@orlu/compass-icons/components/mattermost.js";const f=__f&&__f.default?__f.default:__f;
import l from "./FeatureDiscoveryPanel.module.scss.js";
function x({
  skuLabel: s = "PROFESSIONAL",
  title: c,
  description: o,
  primaryAction: i,
  secondaryAction: r,
  illustration: n,
  className: d = ""
}) {
  return /* @__PURE__ */ a(
    "div",
    {
      className: [l["feature-discovery-panel"], d].filter(Boolean).join(" "),
      children: [
        /* @__PURE__ */ a("div", { className: l["feature-discovery-panel__content"], children: [
          /* @__PURE__ */ a("div", { className: l["feature-discovery-panel__text"], children: [
            /* @__PURE__ */ a("div", { className: l["feature-discovery-panel__title-group"], children: [
              s != null && /* @__PURE__ */ e(
                p,
                {
                  label: s,
                  casing: "all-caps",
                  leadingIcon: /* @__PURE__ */ e(m, { size: "10", glyph: /* @__PURE__ */ e(f, {}) })
                }
              ),
              /* @__PURE__ */ e("h2", { className: l["feature-discovery-panel__title"], children: c })
            ] }),
            /* @__PURE__ */ e("p", { className: l["feature-discovery-panel__description"], children: o })
          ] }),
          (i != null || r != null) && /* @__PURE__ */ a("div", { className: l["feature-discovery-panel__actions"], children: [
            i != null && /* @__PURE__ */ e("div", { className: l["feature-discovery-panel__action"], children: /* @__PURE__ */ e(t, { size: "medium", ...i }) }),
            r != null && /* @__PURE__ */ e("div", { className: l["feature-discovery-panel__action"], children: /* @__PURE__ */ e(t, { size: "medium", ...r }) })
          ] })
        ] }),
        n != null && /* @__PURE__ */ e("div", { className: l["feature-discovery-panel__illustration"], children: /* @__PURE__ */ e(u, { ...n }) })
      ]
    }
  );
}
export {
  x as default
};
//# sourceMappingURL=FeatureDiscoveryPanel.js.map
