import { describe, expect, it } from 'vitest';
import { formatCodeText } from 'text-rich-editor-ts/codeFormat';

describe('formatCodeText', () => {
  it('pretty-prints valid JSON', () => {
    expect(formatCodeText('{"a":1,"b":[2,3]}', 'json')).toBe(
      '{\n  "a": 1,\n  "b": [\n    2,\n    3\n  ]\n}',
    );
  });

  it('indents brace-delimited languages', () => {
    const input = 'function f(){\nconst x=1;\nif(x){\nreturn x;\n}\n}';
    expect(formatCodeText(input, 'js')).toBe(
      'function f(){\n  const x=1;\n  if(x){\n    return x;\n  }\n}',
    );
  });

  it('ignores delimiters inside strings and comments', () => {
    const input = 'const a = "{{{";\n// }}}\n/* } */\nreturn a;';
    expect(formatCodeText(input, 'javascript')).toBe(
      'const a = "{{{";\n// }}}\n/* } */\nreturn a;',
    );
  });

  it('keeps semantic indentation for Python', () => {
    const input = 'def f():\r\n    if True:\r\n        return 1  \r\n';
    expect(formatCodeText(input, 'python')).toBe('def f():\n    if True:\n        return 1');
  });

  it('returns blank input untouched', () => {
    expect(formatCodeText('   ', 'js')).toBe('   ');
  });
});
