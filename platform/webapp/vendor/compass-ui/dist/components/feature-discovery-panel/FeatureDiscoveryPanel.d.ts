import { ReactNode } from 'react';
import { ButtonProps } from '../button/Button';
import { IllustrationProps } from '../illustration/Illustration';
export interface FeatureDiscoveryPanelProps {
    /** SKU tag label. Default: "PROFESSIONAL". Set to null to hide. Accepts translated nodes. */
    skuLabel?: ReactNode;
    /** Panel heading title. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    title: ReactNode;
    /** Body description text. Accepts translated nodes. */
    description: ReactNode;
    /** Primary CTA button props (children = label). */
    primaryAction?: ButtonProps;
    /** Secondary CTA button props (children = label). */
    secondaryAction?: ButtonProps;
    /** Illustration props (children = the SVG component). Rendered in the right column. */
    illustration?: IllustrationProps;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Feature Discovery Panels surface capabilities only available on a higher-tier SKU. They
 * live in the System Console and are visible to admins — never to end users. The goal is to
 * communicate the value of the feature, not gate the UI behind a paywall.
 */
export default function FeatureDiscoveryPanel({ skuLabel, title, description, primaryAction, secondaryAction, illustration, className, }: FeatureDiscoveryPanelProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=FeatureDiscoveryPanel.d.ts.map