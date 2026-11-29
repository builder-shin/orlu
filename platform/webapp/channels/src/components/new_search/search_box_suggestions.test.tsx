// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import {
    renderWithContext,
    screen,
    fireEvent,
    userEvent,
} from 'tests/react_testing_utils';

import SearchBoxSuggestions from './search_box_suggestions';

const TestProviderResultComponent = ({item, term, matchedPretext, isSelection, onClick, onMouseMove}: any) => {
    return (
        <div
            onClick={() => onClick(item.username, matchedPretext)}
            onMouseMove={() => onMouseMove(term)}
            className={isSelection ? 'selected' : ''}
        >
            <span>{item.username}</span>
            <span>{term}</span>
            <span>{matchedPretext}</span>
        </div>
    );
};

describe('components/new_search/SearchBoxSuggestions', () => {
    const baseProps = {
        id: 'test-search-suggestions',
        selectedTerm: '',
        setSelectedTerm: jest.fn(),
        results: {
            matchedPretext: '',
            terms: ['user1', 'user2'],
            items: [{username: 'test-username1'}, {username: 'test-username2'}],
            components: [TestProviderResultComponent, TestProviderResultComponent],
        },
        onSuggestionSelected: jest.fn(),
    };

    test('should show the suggestions and the suggestion header on messages', () => {
        renderWithContext(<SearchBoxSuggestions {...baseProps}/>);
        expect(screen.getByText('test-username1')).toBeInTheDocument();
        expect(screen.getByText('user1')).toBeInTheDocument();
        expect(screen.getByText('test-username2')).toBeInTheDocument();
        expect(screen.getByText('user2')).toBeInTheDocument();
    });

    test('should call the onSuggestionSelected on click', async () => {
        renderWithContext(<SearchBoxSuggestions {...baseProps}/>);
        await userEvent.click(screen.getByText('test-username1'));
        expect(baseProps.onSuggestionSelected).toHaveBeenCalledWith('test-username1', '');
    });

    test('should call the onSuggestionSelected on click with matchedPretext and previous text', async () => {
        const props = {...baseProps, results: {...baseProps.results, matchedPretext: 'test-user'}};
        renderWithContext(<SearchBoxSuggestions {...props}/>);
        await userEvent.click(screen.getByText('test-username1'));
        expect(baseProps.onSuggestionSelected).toHaveBeenCalledWith('test-username1', 'test-user');
    });

    test('should change the selected option on mousemove', () => {
        const props = {...baseProps};
        renderWithContext(<SearchBoxSuggestions {...props}/>);

        // Simulate mouse move to change selection - fireEvent used because userEvent.hover only triggers mouseEnter/mouseOver, not mouseMove
        fireEvent.mouseMove(screen.getByText('test-username2'));
        expect(baseProps.setSelectedTerm).toHaveBeenCalledWith('user2');

        fireEvent.mouseMove(screen.getByText('test-username1'));
        expect(baseProps.setSelectedTerm).toHaveBeenCalledWith('user1');
    });
});
