# orlu Types

This package contains shared type definitions used by the orlu web app.

## Usage

For technologies that support [subpath exports](https://nodejs.org/api/packages.html#subpath-exports), such as Node.js, Webpack, and Babel, you can import these types directly from individual files.

```javascript
import {UserProfile} from '@orlu/types/users';
```

For technologies that don't support that yet, you can add an alias in its package resolution settings to support that.

### Jest

In your Jest config, you can use the `moduleNameMapper` field to add that alias.

```json
{
    "moduleNameMapper": {
        "^@orlu/types/(.*)$": "<rootDir>/node_modules/@orlu/types/lib/$1"
    }
}
```

