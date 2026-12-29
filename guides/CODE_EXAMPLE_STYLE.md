# Code example style

Use this guide when writing or restyling a `code_example` in any language. The [entry schema](ENTRY_SCHEMA.md) defines the field. The [frontend lab](FRONTEND_CODE_EXAMPLE_LAB.md) explains how to run an HTML, CSS, Bootstrap, or React card. Use the [NGINX lab](NGINX_LOCATION_LAB.md) for route examples.

## Choose a technology

Give each example one [primary badge](ENTRY_SCHEMA.md#technology-badges) when the teaching target is clear. Check the technology's documentation and use idiomatic examples. Name the technology in the meaning or context of a new card. Keep its headword natural and its example independently runnable or verifiable in the documented lab.

Propose another card if the same concept is worth practicing in another technology. For example, Go calls a generic function with explicit type arguments in square brackets. TypeScript uses angle brackets. Keep each example on its own card. Skip variants that merely compile unchanged, incidental framework dependencies and overlaps created only by prerequisite tags.

## Store the snippet

Put the snippet in a YAML literal block (`|-`). Indent the block two spaces. Those two spaces are YAML structure and are not part of the snippet. Do not wrap the snippet in Markdown fences. Keep the prose sentence in `example`, so Read Aloud does not speak the code.

The block does not end with an extra blank line. `eol-last` applies when the snippet is saved as a file to run: that file ends with a newline. Do not add a blank display line on the card to satisfy it.

## Read the code on a phone

Aim for 36 columns including indentation. Keep 37–44 columns when that makes a statement easier to follow. Consider splitting lines of 45–60 columns and review every line over 60. These thresholds guide review. The validator has no line-length limit.

- Put explanations immediately above the statement and expected output immediately below it. Keep directives and annotations in the positions required by the language.
- Break long calls between arguments, markup between attributes, and configuration at valid boundaries. Keep short statements together to limit vertical scrolling. Preserve evaluation order, quoted strings, URLs, and significant whitespace.
- Check shell continuations and HTML or JSX text spacing in the target environment. Review comments in context so that quoted text and URLs stay intact.

At widths up to 480 CSS pixels the [card styling](../README.md#set-up-anki-once) wraps long lines visually and displays tabs at two-column stops. The back template keeps leading spaces and tabs with the first visible character. The displayed indent leaves at least four columns for code when space permits. The original whitespace stays selectable. Wider viewports allow horizontal scrolling inside the code block.

When indentation leaves little room for an expression, consider naming an intermediate value or moving a callback out of nested markup. Keep short lines intact where possible. Avoid inserting nonbreaking spaces or HTML into the snippet to control wrapping.

## JavaScript and TypeScript

Format JavaScript, TypeScript, and JSX snippets with these ESLint core rules. LexForge does not install ESLint. The rules are independent of a parser, framework, build tool, and runtime.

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

All nine rules use `warn`.

### Statements, quotes, and comments

End each statement with a semicolon. Use double quotes for strings. Leave a template literal as a template literal. Escape `"` inside a double-quoted string. Put one space after `//`. Leave the comment text itself unchanged, including a printed result that uses single quotes.

```js
const message = "Hello";
const names = [ "Ada", "Grace" ];
names.push("Lin");
console.log(names[0], names.length);
// Ada 3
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

Run the snippet and compare its output with the comment or the behavior the card teaches. For a browser snippet, use the [frontend lab](FRONTEND_CODE_EXAMPLE_LAB.md). Rebuild the export after changing a snippet, then build a second time and compare the bytes.

When changing shared rendering, test the exported cards with the current back template and styling in light and dark modes.

1. At 327 CSS pixels, check [receiver](../entries/receiver-go.yml) and [recover](../entries/recover-go.yml). Each `fmt.Println` should start on the row immediately after the preceding statement or opening brace. Keep the blank lines between functions.
2. Check [table-driven test](../entries/table-driven-test-go.yml) at 180 pixels with default fonts and at 327 pixels with a 30-pixel minimum font size. The indented arguments to `t.Errorf` should wrap without an extra blank row or horizontal scrolling. Check that the code block's `scrollWidth` equals its `clientWidth`.
3. At 480 pixels, check that long lines wrap inside the block. At 481 pixels and above, check that long lines scroll inside the block without widening the card.
4. Copy the rendered code into a plain-text editor and compare it with the decoded YAML value. Indentation and blank lines must match, even where the displayed indent was shortened. Visual wraps must leave no extra line breaks.
