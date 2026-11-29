import { jsx as t, jsxs as m } from "react/jsx-runtime";
import o from "../button/Button.js";
import c from "../illustration/Illustration.js";
import p from "../scrollbar/Scrollbar.js";
import e from "./EmptyState.module.scss.js";
function u({
  illustration: l,
  title: r,
  description: s,
  action: a,
  className: i = "",
  ...n
}) {
  return /* @__PURE__ */ t(
    p,
    {
      ...n,
      className: [e["empty-state"], i].filter(Boolean).join(" "),
      children: /* @__PURE__ */ m("div", { className: e["empty-state__container"], children: [
        l != null && /* @__PURE__ */ t("div", { className: e["empty-state__illustration"], children: /* @__PURE__ */ t(c, { ...l }) }),
        /* @__PURE__ */ m("div", { className: e["empty-state__titles"], children: [
          /* @__PURE__ */ t("h2", { className: e["empty-state__title"], children: r }),
          s != null && /* @__PURE__ */ t("p", { className: e["empty-state__description"], children: s })
        ] }),
        a != null && /* @__PURE__ */ t("div", { className: e["empty-state__action"], children: /* @__PURE__ */ t(o, { ...a }) })
      ] })
    }
  );
}
export {
  u as default
};
//# sourceMappingURL=EmptyState.js.map
