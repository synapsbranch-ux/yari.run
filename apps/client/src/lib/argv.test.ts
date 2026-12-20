import { describe, expect, it } from 'vitest';
import { joinCommand, splitCommand } from './argv';

describe('splitCommand', () => {
  it('splits plain words', () => {
    expect(splitCommand('  aider --model  yari ')).toEqual({ argv: ['aider', '--model', 'yari'] });
  });
  it('keeps quoted text together', () => {
    expect(splitCommand(`sh -c 'echo "hi there"; exec bash'`).argv).toEqual([
      'sh',
      '-c',
      'echo "hi there"; exec bash'
    ]);
    expect(splitCommand('run "a \\"b\\" c" ""').argv).toEqual(['run', 'a "b" c', '']);
  });
  it('reports an unclosed quote', () => {
    expect(splitCommand("echo 'oops").error).toBe('Close the single quote');
  });
  it('round-trips through joinCommand', () => {
    const argv = ['sh', '-c', `echo "it's $HOME"`, '', 'plain'];
    expect(joinCommand(argv)).toBe(`sh -c 'echo "it'\\''s $HOME"' '' plain`);
    expect(splitCommand(joinCommand(argv)).argv).toEqual(argv);
  });
});
