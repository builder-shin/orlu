import { jsxs as u, jsx as _ } from "react/jsx-runtime";
import { forwardRef as O, useId as Q, useState as N, useCallback as f } from "react";
import { toKebab as W } from "../../utils/string.js";
import e from "./TextArea.module.scss.js";
const L = O(
  function({
    className: j = "",
    size: y = "medium",
    label: d,
    invalid: v = !1,
    maxLength: l,
    showCharacterCount: m = !1,
    id: I,
    value: c,
    defaultValue: x,
    placeholder: h,
    onFocus: s,
    onBlur: r,
    onChange: i,
    disabled: V,
    readOnly: z,
    rows: A = 3,
    "aria-describedby": F,
    ...T
  }, $) {
    const k = Q(), n = I ?? k, a = c !== void 0, [w, C] = N(
      x ?? ""
    ), o = a ? c : w, K = o != null && o !== "", [R, b] = N(!1), S = R || K, U = f(
      (t) => {
        b(!0), s == null || s(t);
      },
      [s]
    ), q = f(
      (t) => {
        b(!1), r == null || r(t);
      },
      [r]
    ), D = f(
      (t) => {
        a || C(t.target.value), i == null || i(t);
      },
      [a, i]
    ), E = e[`text-area--size-${W(y)}`], G = v ? e["text-area--invalid"] : "", H = d != null && S ? e["text-area--label-floated"] : "", J = [
      e["text-area"],
      E,
      G,
      H,
      j
    ].filter(Boolean).join(" "), M = typeof o == "string" ? o.length : 0, p = m && l != null ? `${n}-counter` : void 0;
    return /* @__PURE__ */ u("div", { className: J, children: [
      /* @__PURE__ */ u("div", { className: e["text-area__wrapper"], children: [
        d != null && /* @__PURE__ */ _("label", { className: e["text-area__label"], htmlFor: n, children: d }),
        /* @__PURE__ */ _(
          "textarea",
          {
            ref: $,
            id: n,
            className: e["text-area__input"],
            value: a ? c : void 0,
            defaultValue: a ? void 0 : x,
            placeholder: h,
            maxLength: l,
            disabled: V,
            readOnly: z,
            rows: A,
            "aria-invalid": v ? !0 : void 0,
            "aria-describedby": [F, p].filter(Boolean).join(" ") || void 0,
            onFocus: U,
            onBlur: q,
            onChange: D,
            ...T
          }
        )
      ] }),
      m && l != null && /* @__PURE__ */ u(
        "div",
        {
          id: p,
          className: e["text-area__counter"],
          "aria-live": "polite",
          children: [
            M,
            " / ",
            l
          ]
        }
      )
    ] });
  }
);
export {
  L as default
};
//# sourceMappingURL=TextArea.js.map
