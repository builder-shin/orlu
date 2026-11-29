// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// 영업 문의 링크는 제공하지 않으므로 아무 동작도 하지 않는다.
export default function useOpenSalesLink(): [() => void, string] {
    return [() => {}, ''];
}
