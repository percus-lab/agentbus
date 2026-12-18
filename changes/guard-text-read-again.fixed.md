- **Forbid sees a command in quoted text that bash expands later,** such as
  `PS4='$(git push)'; set -x` or `read 'a[$(git push)]'`. A variable set to
  such text is refused even when it is only printed.
