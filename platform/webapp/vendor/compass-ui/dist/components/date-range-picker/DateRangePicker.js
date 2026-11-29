import { jsxs as _, jsx as s } from "react/jsx-runtime";
import { useId as qe, useRef as G, useState as b, useCallback as m, useEffect as $ } from "react";
import He from "../button/Button.js";
import ue, { ICON_BUTTON_ICON_SIZES as de } from "../icon-button/IconButton.js";
import F from "../icon/Icon.js";
import __pe from "@orlu/compass-icons/components/calendar-outline.js";const pe=__pe&&__pe.default?__pe.default:__pe;
import __Ve from "@orlu/compass-icons/components/chevron-down.js";const Ve=__Ve&&__Ve.default?__Ve.default:__Ve;
import __We from "@orlu/compass-icons/components/chevron-left.js";const We=__We&&__We.default?__We.default:__We;
import __Je from "@orlu/compass-icons/components/chevron-right.js";const Je=__Je&&__Je.default?__Je.default:__Je;
import { useAnchoredPopupPortal as Ue } from "../../hooks/use-anchored-popup-portal.js";
import { useOutsideClose as Ge } from "../../hooks/use-outside-close.js";
import { usePopoverTransition as Ze } from "../../hooks/use-popover-transition.js";
import a from "./DateRangePicker.module.scss.js";
const Qe = 360, Xe = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"], et = [
  "January",
  "February",
  "March",
  "April",
  "May",
  "June",
  "July",
  "August",
  "September",
  "October",
  "November",
  "December"
];
function tt(c) {
  if (!c) return "";
  const [r, p, k] = c.split("-");
  return `${p}/${k}/${r}`;
}
function Z(c, r, p) {
  return `${c}-${String(r + 1).padStart(2, "0")}-${String(p).padStart(2, "0")}`;
}
function Q(c, r) {
  return new Date(c, r + 1, 0).getDate();
}
function rt(c, r) {
  return new Date(c, r, 1).getDay();
}
function X(c, r) {
  return c === r;
}
function nt(c, r, p) {
  if (!r || !p) return !1;
  const [k, E] = r < p ? [r, p] : [p, r];
  return c > k && c < E;
}
function x(c, r, p) {
  if (!c) return null;
  const [k, E, S] = c.split("-").map(Number);
  return k === r && E === p + 1 ? S : null;
}
function yt({
  className: c = "",
  mode: r = "date",
  value: p,
  startDate: k,
  endDate: E,
  onChange: S,
  onRangeChange: O,
  disabled: D,
  id: fe,
  portalContainer: me = null,
  zIndex: ge,
  placeholder: he = "mm/dd/yyyy",
  formatDate: P = tt,
  monthNames: ee = et,
  weekdayNames: ye = Xe,
  dialogLabel: ve = "Date picker",
  todayLabel: ke = "Today",
  previousMonthLabel: De = "Previous month",
  nextMonthLabel: _e = "Next month"
}) {
  const be = qe(), te = fe ?? be, re = `${te}-popover`, z = G(null), j = G(null), L = G(null), M = /* @__PURE__ */ new Date(), Y = Z(
    M.getFullYear(),
    M.getMonth(),
    M.getDate()
  ), [i, B] = b(M.getFullYear()), [o, C] = b(M.getMonth()), [l, K] = b(!1), [q, w] = b(1), [we, Ie] = b(""), [Ne, ne] = b(""), [Ee, ae] = b(""), I = p ?? we, u = k ?? Ne, g = E ?? Ee, Se = r === "date" ? !!I : !!u, { mounted: H, visible: V } = Ze(l), {
    placement: Me,
    style: Ae,
    portalRef: R,
    renderPortal: Fe
  } = Ue(j, H, {
    preferredHeight: Qe,
    portalContainer: me,
    zIndex: ge,
    matchWidth: !1
  }), h = m((e = !0) => {
    var t;
    K(!1), e && ((t = j.current) == null || t.focus());
  }, []);
  Ge(z, l, () => h(!0), R), $(() => {
    if (!l) return;
    function e(t) {
      t.key === "Escape" && (t.preventDefault(), h(!0));
    }
    return document.addEventListener("keydown", e), () => document.removeEventListener("keydown", e);
  }, [l, h]), $(() => {
    if (!l) return;
    function e(t) {
      var d, f;
      const n = t.target;
      n && ((d = z.current) != null && d.contains(n) || (f = R.current) != null && f.contains(n) || h(!1));
    }
    return document.addEventListener("focusin", e), () => document.removeEventListener("focusin", e);
  }, [l, h, R]);
  const v = Q(i, o), Be = m(() => {
    if (r === "date") {
      const t = x(I, i, o);
      if (t) return t;
    } else {
      const t = x(g, i, o);
      if (t) return t;
      const n = x(u, i, o);
      if (n) return n;
    }
    const e = x(Y, i, o);
    return e || 1;
  }, [
    r,
    I,
    u,
    g,
    i,
    o,
    Y
  ]);
  $(() => {
    if (!l || !V) return;
    const e = Be();
    w(e);
    const t = requestAnimationFrame(() => {
      var n, d;
      (d = (n = L.current) == null ? void 0 : n.querySelector(`[data-day="${e}"]`)) == null || d.focus();
    });
    return () => cancelAnimationFrame(t);
  }, [l, V]);
  const y = m((e) => {
    w(e), requestAnimationFrame(() => {
      var t, n;
      (n = (t = L.current) == null ? void 0 : t.querySelector(`[data-day="${e}"]`)) == null || n.focus();
    });
  }, []), W = m(() => {
    D || K((e) => !e);
  }, [D]), Ce = m(() => {
    C((e) => e === 0 ? (B((t) => t - 1), 11) : e - 1);
  }, []), Re = m(() => {
    C((e) => e === 11 ? (B((t) => t + 1), 0) : e + 1);
  }, []), N = m(
    (e, t) => {
      const n = e === -1 ? o === 0 ? 11 : o - 1 : o === 11 ? 0 : o + 1, d = e === -1 ? o === 0 ? i - 1 : i : o === 11 ? i + 1 : i, f = Q(d, n);
      B(d), C(n), y(Math.min(t, f));
    },
    [o, i, y]
  ), Te = m(() => {
    const e = /* @__PURE__ */ new Date();
    B(e.getFullYear()), C(e.getMonth()), y(e.getDate());
  }, [y]), J = m(
    (e, t) => {
      if (r === "date")
        S ? S(e) : Ie(e), h(!0);
      else if (!u || u && g)
        ne(e), ae(""), w(t);
      else {
        const [n, d] = e >= u ? [u, e] : [e, u];
        O ? O(n, d) : (ne(n), ae(d)), h(!0);
      }
    },
    [r, u, g, S, O, h]
  ), A = m(
    (e) => {
      const t = q + e;
      if (t >= 1 && t <= v) {
        y(t);
        return;
      }
      t < 1 ? N(
        -1,
        Q(
          o === 0 ? i - 1 : i,
          o === 0 ? 11 : o - 1
        ) + t
      ) : N(1, t - v);
    },
    [
      q,
      v,
      o,
      i,
      y,
      N
    ]
  ), $e = m(
    (e, t) => {
      switch (e.key) {
        case "ArrowLeft":
          e.preventDefault(), A(-1);
          break;
        case "ArrowRight":
          e.preventDefault(), A(1);
          break;
        case "ArrowUp":
          e.preventDefault(), A(-7);
          break;
        case "ArrowDown":
          e.preventDefault(), A(7);
          break;
        case "Home":
          e.preventDefault(), y(1);
          break;
        case "End":
          e.preventDefault(), y(v);
          break;
        case "PageUp":
          e.preventDefault(), N(-1, t);
          break;
        case "PageDown":
          e.preventDefault(), N(1, t);
          break;
        case "Enter":
        case " ":
          e.preventDefault(), w(t), J(Z(i, o, t), t);
          break;
      }
    },
    [
      A,
      y,
      v,
      N,
      J,
      i,
      o
    ]
  ), xe = m(
    (e) => {
      if (!D)
        switch (e.key) {
          case "Enter":
          case " ":
            e.preventDefault(), W();
            break;
          case "ArrowDown":
            l || (e.preventDefault(), K(!0));
            break;
          case "Escape":
            l && (e.preventDefault(), h(!0));
            break;
        }
    },
    [D, W, l, h]
  );
  $(() => {
    l && w((e) => Math.min(Math.max(1, e), v));
  }, [l, v, o, i]);
  const Oe = rt(i, o), T = [
    ...Array(Oe).fill(null),
    ...Array.from({ length: v }, (e, t) => t + 1)
  ];
  for (; T.length % 7 !== 0; ) T.push(null);
  const oe = [];
  for (let e = 0; e < T.length; e += 7) oe.push(T.slice(e, e + 7));
  const Pe = r === "date" ? I ? P(I) : "" : u ? `${P(u)}${g ? ` – ${P(g)}` : ""}` : "", ze = [
    a["date-range-picker"],
    l ? a["date-range-picker--open"] : "",
    D ? a["date-range-picker--disabled"] : "",
    c
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ _("div", { ref: z, className: ze, children: [
    /* @__PURE__ */ _(
      "div",
      {
        ref: j,
        className: a["date-range-picker__trigger"],
        role: "button",
        "aria-haspopup": "dialog",
        "aria-expanded": l,
        "aria-controls": H ? re : void 0,
        "aria-disabled": D || void 0,
        tabIndex: D ? -1 : 0,
        id: te,
        "data-has-value": Se ? "" : void 0,
        onClick: W,
        onKeyDown: xe,
        children: [
          /* @__PURE__ */ s(
            "span",
            {
              className: a["date-range-picker__calendar-icon"],
              "aria-hidden": !0,
              children: /* @__PURE__ */ s(F, { size: "16", glyph: /* @__PURE__ */ s(pe, {}) })
            }
          ),
          /* @__PURE__ */ s("span", { className: a["date-range-picker__value"], children: Pe || he }),
          /* @__PURE__ */ s("span", { className: a["date-range-picker__chevron"], "aria-hidden": !0, children: /* @__PURE__ */ s(F, { size: "16", glyph: /* @__PURE__ */ s(Ve, {}) }) })
        ]
      }
    ),
    H && Fe(
      /* @__PURE__ */ _(
        "div",
        {
          ref: R,
          id: re,
          className: [
            a["date-range-picker__popover"],
            Me === "above" ? a["date-range-picker__popover--above"] : "",
            V ? a["date-range-picker__popover--visible"] : ""
          ].filter(Boolean).join(" "),
          style: Ae,
          role: "dialog",
          "aria-modal": "false",
          "aria-label": ve,
          children: [
            /* @__PURE__ */ _("div", { className: a["date-range-picker__header"], children: [
              /* @__PURE__ */ _(
                "span",
                {
                  className: a["date-range-picker__month-label"],
                  "aria-live": "polite",
                  children: [
                    ee[o],
                    " ",
                    i
                  ]
                }
              ),
              /* @__PURE__ */ _("div", { className: a["date-range-picker__header-actions"], children: [
                /* @__PURE__ */ s(
                  He,
                  {
                    emphasis: "quaternary",
                    size: "small",
                    leadingIcon: /* @__PURE__ */ s(F, { size: "16", glyph: /* @__PURE__ */ s(pe, {}) }),
                    onClick: Te,
                    children: ke
                  }
                ),
                /* @__PURE__ */ _("div", { className: a["date-range-picker__nav-buttons"], children: [
                  /* @__PURE__ */ s(
                    ue,
                    {
                      size: "medium",
                      padding: "compact",
                      icon: /* @__PURE__ */ s(
                        F,
                        {
                          size: de.medium,
                          glyph: /* @__PURE__ */ s(We, {})
                        }
                      ),
                      onClick: Ce,
                      "aria-label": De
                    }
                  ),
                  /* @__PURE__ */ s(
                    ue,
                    {
                      size: "medium",
                      padding: "compact",
                      icon: /* @__PURE__ */ s(
                        F,
                        {
                          size: de.medium,
                          glyph: /* @__PURE__ */ s(Je, {})
                        }
                      ),
                      onClick: Re,
                      "aria-label": _e
                    }
                  )
                ] })
              ] })
            ] }),
            /* @__PURE__ */ s("div", { className: a["date-range-picker__weekdays"], "aria-hidden": !0, children: ye.map((e, t) => /* @__PURE__ */ s("span", { className: a["date-range-picker__weekday"], children: e }, t)) }),
            /* @__PURE__ */ s(
              "div",
              {
                ref: L,
                className: a["date-range-picker__grid"],
                role: "grid",
                "aria-label": `${ee[o]} ${i}`,
                children: oe.map((e, t) => /* @__PURE__ */ s(
                  "div",
                  {
                    className: a["date-range-picker__week"],
                    role: "row",
                    children: e.map((n, d) => {
                      if (n == null)
                        return /* @__PURE__ */ s(
                          "span",
                          {
                            className: a["date-range-picker__day-empty"],
                            role: "gridcell"
                          },
                          d
                        );
                      const f = Z(i, o, n), se = f === Y, ie = r === "range" && X(f, u), ce = r === "range" && !!g && X(f, g), U = r === "date" ? X(f, I) : ie || ce, je = r === "range" && nt(f, u, g), le = r === "range" && !!u && !!g && u !== g, Le = [
                        a["date-range-picker__day-cell"],
                        je ? a["date-range-picker__day-cell--in-range"] : "",
                        le && ie ? a["date-range-picker__day-cell--range-start"] : "",
                        le && ce ? a["date-range-picker__day-cell--range-end"] : ""
                      ].filter(Boolean).join(" "), Ye = [
                        a["date-range-picker__day"],
                        U ? a["date-range-picker__day--selected"] : "",
                        se && !U ? a["date-range-picker__day--today"] : ""
                      ].filter(Boolean).join(" ");
                      return /* @__PURE__ */ s("div", { className: Le, role: "gridcell", children: /* @__PURE__ */ s(
                        "button",
                        {
                          type: "button",
                          className: Ye,
                          "data-day": n,
                          tabIndex: q === n ? 0 : -1,
                          onClick: () => J(f, n),
                          onFocus: () => w(n),
                          onKeyDown: (Ke) => $e(Ke, n),
                          "aria-label": f,
                          "aria-pressed": U,
                          "aria-current": se ? "date" : void 0,
                          children: n
                        }
                      ) }, d);
                    })
                  },
                  t
                ))
              }
            )
          ]
        }
      )
    )
  ] });
}
export {
  yt as default
};
//# sourceMappingURL=DateRangePicker.js.map
