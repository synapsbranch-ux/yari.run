/**
 * Splits a command line into arguments the way a POSIX shell would for plain words: whitespace
 * separates arguments, single quotes keep text as is, double quotes keep spaces and allow \" and
 * \\. Nothing is expanded. Returns an error for an unclosed quote.
 */
export function splitCommand(line: string): { argv: string[]; error?: string } {
  const argv: string[] = [];
  let cur = '';
  let inWord = false;
  let quote: "'" | '"' | null = null;
  for (let i = 0; i < line.length; i++) {
    const c = line[i];
    if (quote === "'") {
      if (c === "'") quote = null;
      else cur += c;
      continue;
    }
    if (quote === '"') {
      if (c === '"') quote = null;
      else if (c === '\\' && (line[i + 1] === '"' || line[i + 1] === '\\')) cur += line[++i];
      else cur += c;
      continue;
    }
    if (c === "'" || c === '"') {
      quote = c;
      inWord = true;
    } else if (c === '\\' && i + 1 < line.length) {
      cur += line[++i];
      inWord = true;
    } else if (/\s/.test(c)) {
      if (inWord) argv.push(cur);
      cur = '';
      inWord = false;
    } else {
      cur += c;
      inWord = true;
    }
  }
  if (quote) return { argv: [], error: `Close the ${quote === '"' ? 'double' : 'single'} quote` };
  if (inWord) argv.push(cur);
  return { argv };
}

/** Joins arguments back into a command line that splitCommand reads the same way. */
export function joinCommand(argv: string[]): string {
  return argv
    .map((a) => (a !== '' && /^[\w@%+=:,./-]+$/.test(a) ? a : `'${a.replaceAll("'", `'\\''`)}'`))
    .join(' ');
}
