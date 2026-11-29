/** Fallback for `--duration-quick` when the token is not available. */
export declare const POPOVER_TRANSITION_MS = 150;
/**
 * Keeps a surface mounted for the duration of its exit animation so the close
 * transition can play before React unmounts the node. The exit wait is read
 * from `durationToken` (default `--duration-quick`) so it always matches the
 * CSS transition. See CLAUDE.md: "Animation: popover panel open/close".
 */
export declare function usePopoverTransition(open: boolean, durationToken?: string): {
    mounted: boolean;
    visible: boolean;
};
//# sourceMappingURL=use-popover-transition.d.ts.map