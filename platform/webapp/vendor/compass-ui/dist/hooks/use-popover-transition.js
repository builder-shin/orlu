import { useState as o, useEffect as c } from "react";
import { readDurationMs as f } from "../utils/duration.js";
const l = 150;
function w(e, r = "--duration-quick") {
  const [a, i] = o(e), [s, n] = o(!1);
  return c(() => {
    if (e) {
      i(!0);
      let t = 0;
      const m = requestAnimationFrame(() => {
        t = requestAnimationFrame(() => n(!0));
      });
      return () => {
        cancelAnimationFrame(m), t && cancelAnimationFrame(t);
      };
    }
    n(!1);
    const u = window.setTimeout(
      () => i(!1),
      f(r, l)
    );
    return () => window.clearTimeout(u);
  }, [e, r]), { mounted: a, visible: s };
}
export {
  l as POPOVER_TRANSITION_MS,
  w as usePopoverTransition
};
//# sourceMappingURL=use-popover-transition.js.map
