// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import useCWSAvailabilityCheck, {CSWAvailabilityCheckTypes} from './useCWSAvailabilityCheck';

export type UseOpenPricingModalReturn = {
    openPricingModal: () => void;
    isAirGapped: boolean;
};

// 가격 안내 페이지는 제공하지 않으므로 openPricingModal은 아무 동작도 하지 않는다.
export default function useOpenPricingModal(): UseOpenPricingModalReturn {
    const cwsAvailability = useCWSAvailabilityCheck();

    return {
        openPricingModal: () => {},
        isAirGapped: cwsAvailability === CSWAvailabilityCheckTypes.Unavailable,
    };
}
