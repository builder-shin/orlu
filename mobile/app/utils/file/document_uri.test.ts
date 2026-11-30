// Copyright (c) 2015-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {getDocumentCacheURI, getLocalFilePathFromFile} from './index';

it.each(['report%25.txt', 'report%2f.txt', '한 글%#?.txt', 'normal.txt'])('passes a literal cached filename to the document viewer: %s', (name) => {
    const file = {id: 'abc', name, extension: 'txt'} as FileInfo;
    const raw = getLocalFilePathFromFile('server', file);
    const uri = getDocumentCacheURI('server', file);
    expect(decodeURIComponent(uri.split('/').pop()!)).toBe(raw.split('/').pop());
    expect(uri).not.toMatch(/[?#]/);
});
