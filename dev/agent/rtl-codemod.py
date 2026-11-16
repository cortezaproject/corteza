#!/usr/bin/env python3
"""Rewrites left/right Tailwind utilities and CSS properties in .vue files to
their start/end forms, the ones the UI ratchet's physical-direction rule asks for.

Usage: python3 dev/agent/rtl-codemod.py FILE...   (edits in place, prints a count per file)

Only class-ish attributes of the template (names containing 'class', or :pt)
and <style> blocks are touched. Utilities paired with a translate-x on the same
attribute are left for a hand review and reported.
"""
import re
import sys

PREFIX = r'(?P<pre>(?:[\w\-\[\]&>*:.@/]+:)*!?)'

CLASS_MAP = [
    (r'(?P<neg>-?)ml-', r'\g<neg>ms-'),
    (r'(?P<neg>-?)mr-', r'\g<neg>me-'),
    (r'pl-', 'ps-'),
    (r'pr-', 'pe-'),
    (r'scroll-ml-', 'scroll-ms-'),
    (r'scroll-mr-', 'scroll-me-'),
    (r'scroll-pl-', 'scroll-ps-'),
    (r'scroll-pr-', 'scroll-pe-'),
    (r'(?P<neg>-?)left-(?!1/2\b)(?=[\d\[]|auto\b|full\b|px\b)', r'\g<neg>start-'),
    (r'(?P<neg>-?)right-(?!1/2\b)(?=[\d\[]|auto\b|full\b|px\b)', r'\g<neg>end-'),
    (r'border-l(?=-|\b)', 'border-s'),
    (r'border-r(?=-|\b)', 'border-e'),
    (r'rounded-tl(?=-|\b)', 'rounded-ss'),
    (r'rounded-tr(?=-|\b)', 'rounded-se'),
    (r'rounded-bl(?=-|\b)', 'rounded-es'),
    (r'rounded-br(?=-|\b)', 'rounded-ee'),
    (r'rounded-l(?=-|\b)', 'rounded-s'),
    (r'rounded-r(?=-|\b)', 'rounded-e'),
    (r'text-left\b', 'text-start'),
    (r'text-right\b', 'text-end'),
    (r'float-left\b', 'float-start'),
    (r'float-right\b', 'float-end'),
    (r'clear-left\b', 'clear-start'),
    (r'clear-right\b', 'clear-end'),
]

CLASS_RES = [(re.compile(r'(?<![\w\-])' + PREFIX + pat), rep) for pat, rep in CLASS_MAP]


def rewrite_classes(value):
    n = 0
    for rx, rep in CLASS_RES:
        def sub2(m, rep=rep):
            nonlocal n
            n += 1
            out = re.sub(r'\\g<(\w+)>', lambda g: m.group(g.group(1)) or '', rep)
            return m.group('pre') + out
        value = rx.sub(sub2, value)
    return value, n


CSS_MAP = [
    (r'margin-left(?=\s*:)', 'margin-inline-start'),
    (r'margin-right(?=\s*:)', 'margin-inline-end'),
    (r'padding-left(?=\s*:)', 'padding-inline-start'),
    (r'padding-right(?=\s*:)', 'padding-inline-end'),
    (r'scroll-margin-left(?=\s*:)', 'scroll-margin-inline-start'),
    (r'scroll-margin-right(?=\s*:)', 'scroll-margin-inline-end'),
    (r'border-top-left-radius(?=\s*:)', 'border-start-start-radius'),
    (r'border-top-right-radius(?=\s*:)', 'border-start-end-radius'),
    (r'border-bottom-left-radius(?=\s*:)', 'border-end-start-radius'),
    (r'border-bottom-right-radius(?=\s*:)', 'border-end-end-radius'),
    (r'border-left(?P<rest>-[a-z]+)?(?=\s*:)', r'border-inline-start\g<rest>'),
    (r'border-right(?P<rest>-[a-z]+)?(?=\s*:)', r'border-inline-end\g<rest>'),
    (r'(?<![\w-])left(?=\s*:(?!\s*50%))', 'inset-inline-start'),
    (r'(?<![\w-])right(?=\s*:(?!\s*50%))', 'inset-inline-end'),
    (r'(?P<p>text-align\s*:\s*)left\b', r'\g<p>start'),
    (r'(?P<p>text-align\s*:\s*)right\b', r'\g<p>end'),
    (r'(?P<p>float\s*:\s*)left\b', r'\g<p>inline-start'),
    (r'(?P<p>float\s*:\s*)right\b', r'\g<p>inline-end'),
]
CSS_RES = [(re.compile(r'(?<![\w-])' + pat if not pat.startswith('(?<!') else pat), rep) for pat, rep in CSS_MAP]


def rewrite_css(block):
    out, n = [], 0
    for line in block.split('\n'):
        if 'rtl:ignore' in line:
            out.append(line)
            continue
        if re.search(r'@apply\s', line):
            new, k = rewrite_classes(line)
            n += k
            out.append(new)
            continue
        for rx, rep in CSS_RES:
            line, k = rx.subn(lambda m, rep=rep: re.sub(r'\\g<(\w+)>', lambda g: m.group(g.group(1)) or '', rep), line)
            n += k
        out.append(line)
    return '\n'.join(out), n


ATTR = re.compile(r'(\s)([:@#\w.-]+)="([^"]*)"')


def process(text):
    total, flagged = 0, []
    start = text.find('<template')
    end = text.rfind('</template>')
    if start >= 0 and end > start:
        tpl = text[start:end]

        def attr(m):
            nonlocal total
            name, value = m.group(2), m.group(3)
            if not re.search(r'class|^:?pt$', name, re.I):
                return m.group(0)
            if re.search(r'(?<![\w-])-?translate-x-', value) and re.search(r'(?<![\w-])-?(left|right)-(?!1/2\b)', value):
                flagged.append(value)
                return m.group(0)
            new, k = rewrite_classes(value)
            total += k
            return m.group(1) + name + '="' + new + '"'

        tpl = ATTR.sub(attr, tpl)
        text = text[:start] + tpl + text[end:]

    def style(m):
        nonlocal total
        new, k = rewrite_css(m.group(2))
        total += k
        return m.group(1) + new + m.group(3)

    text = re.sub(r'(<style[^>]*>)([\s\S]*?)(</style>)', style, text)
    return text, total, flagged


if __name__ == '__main__':
    for path in sys.argv[1:]:
        src = open(path).read()
        out, n, flagged = process(src)
        if out != src:
            open(path, 'w').write(out)
        if n or flagged:
            print(f'{n:3d} {path}' + (f'   REVIEW translate: {flagged}' if flagged else ''))
