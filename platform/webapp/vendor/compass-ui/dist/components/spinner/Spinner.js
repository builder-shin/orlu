import { jsx as h } from "react/jsx-runtime";
import e from "./Spinner.module.scss.js";
function x({
  size: s = "16",
  inverted: n = !1,
  className: r = "",
  "aria-label": a = "Loading",
  style: i,
  ...o
}) {
  const t = Number(s), l = Math.max(1, Math.min(3, Math.round(t * 0.1))), p = [
    e.spinner,
    n ? e["spinner--inverted"] : "",
    r
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ h(
    "span",
    {
      className: p,
      role: "status",
      "aria-label": a,
      style: {
        width: `${t}px`,
        height: `${t}px`,
        "--spinner-stroke-width": `${l}px`,
        ...i
      },
      ...o
    }
  );
}
export {
  x as default
};
//# sourceMappingURL=Spinner.js.map
