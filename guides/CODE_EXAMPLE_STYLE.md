# Code example style

Use this guide when writing or restyling a JavaScript or TypeScript `code_example`. The [entry schema](ENTRY_SCHEMA.md) defines the field. The [frontend lab](FRONTEND_CODE_EXAMPLE_LAB.md) explains how to run an HTML, CSS, Bootstrap, or React card. Go, HTML, CSS, SCSS, Nginx, and shell snippets keep the layout already used by those cards.

## Store the snippet

Put the snippet in a YAML literal block (`|-`). Indent the block two spaces. Those two spaces are YAML structure and are not part of the snippet. Do not wrap the snippet in Markdown fences. Keep the prose sentence in `example`, so Read Aloud does not speak the code.

The block does not end with an extra blank line. `eol-last` applies when the snippet is saved as a file to run: that file ends with a newline. Do not add a blank display line on the card to satisfy it.

## JavaScript and TypeScript

Format JavaScript, TypeScript, and JSX snippets with these ESLint core rules. LexForge does not install ESLint. The rules are independent of a parser, framework, build tool, and runtime. Cards tagged only `react` were not restyled when the `javascript` and `typescript` cards were aligned, so apply this style the next time one of those cards is edited.

```json
{
  "rules": {
    "semi": ["warn", "always"],
    "quotes": ["warn", "double"],
    "indent": ["warn", 2, { "SwitchCase": 1 }],
    "comma-dangle": ["warn", "always-multiline"],
    "eol-last": ["warn", "always"],
    "spaced-comment": ["warn", "always"],
    "object-curly-spacing": ["warn", "always"],
    "array-bracket-spacing": ["warn", "always"],
    "object-curly-newline": [
      "warn",
      {
        "ImportDeclaration": {
          "multiline": true,
          "minProperties": 4
        }
      }
    ]
  }
}
```

All nine rules use `warn`. On a card tagged `javascript` or `typescript`, a scratch check with these rules reports no warnings. A card tagged only `react` can still warn until it is edited to this style.

### Statements, quotes, and comments

End each statement with a semicolon. Use double quotes for strings. Leave a template literal as a template literal. Escape `"` inside a double-quoted string. Put one space after `//`. Leave the comment text itself unchanged, including a printed result that uses single quotes.

```js
const message = "Hello";
const names = [ "Ada", "Grace" ];
console.log(names[0], names.length); // Ada 3
console.log(await Promise.all([ slow, fast ])); // [ 'first', 'second' ]
```

### Indentation

Use two spaces for each indentation level. Indent `case` and `default` one level inside `switch`. Do not use tabs in a JavaScript or TypeScript snippet.

```js
switch (status) {
  case "ready":
    start();
    break;
}
```

### Brackets and braces

Put spaces inside array literals and array destructuring. Put spaces inside nonempty object braces. Leave an empty `[]` or `{}` empty.

```js
const names = [ "Ada", "Grace" ];
const [ id, name ] = record;
const ticket = { seat: "A1" };
```

These brackets are not array literals. Leave them closed up:

- A TypeScript tuple type, such as `[number, string]`.
- Indexed access and computed members, such as `names[0]` and `items[0]`.
- A template placeholder, such as `` `${Key}Changed` ``.

An array hole stays a hole. The space required by `array-bracket-spacing` does not insert an element:

```js
const sparse = [ , undefined ];
```

### Multiline commas and imports

Add a trailing comma when an array, object, argument list, or parameter list spans more than one line. Do not add one to a single-line structure. Do not replace the semicolons that separate interface members or type members with commas.

An import with four or more names occupies multiple lines and has a trailing comma. Break an import that is already multiline.

```js
const search = {
  label: "Query",
  submit,
};

import {
  first,
  second,
  third,
  fourth,
} from "example-package";
```

## Check a snippet

Run the snippet and compare its output with the comment or the behavior the card teaches. For a browser snippet, use the [frontend lab](FRONTEND_CODE_EXAMPLE_LAB.md). A formatting change still needs a rebuilt export before Anki shows it. Rebuild the export after changing a snippet, then build a second time and compare the bytes.
