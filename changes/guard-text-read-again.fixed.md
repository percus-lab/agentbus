- **Forbid sees a command in quoted text that bash expands later,** such as
  `PS4='$(git push)'; set -x` or `read 'a[$(git push)]'`: the value of an
  assignment or of `${x:=…}`, and an array subscript in `read`, `unset`, `let`,
  `test`, `wait -p`, `printf -v`, `[[ ]]` or `(( ))`. A variable set to such
  text is refused even when it is only printed. A value that bash decodes as a
  prompt into a substitution (`\044(` for `$(`, a run of backslashes before
  `$(`) is probed as a command the guard cannot read, so a forbid entry refuses
  it. Not seen: text that reaches a variable by `read` or `printf -v`, or that
  is built at run time or in pieces.
