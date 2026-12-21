package gateway

import "testing"

// Bash expands some quoted text again after the line that holds it (#560).
// Each refused line here, but the one marked "not run", was run in bash 5.2
// with a harmless command in place of the forbidden one, and bash ran it
// (the `sudo env` line was not run: it needs sudo).
func TestForbiddenSeesTextBashExpandsAgain(t *testing.T) {
	r := Rules{Allow: []string{"*"}, Forbid: []string{"git push"}, Unlisted: Ask}
	refused := map[string][]string{
		"the lines of the issue": {
			`PS4='$(git push)' bash -xc true`,
			`PS4='$(git push)'; set -x; true`,
			`x='a[$(git push)]'; (( x ))`,
			`x='a[$(git push)]'; echo $(( x ))`,
			`x='a[$(git push)]'; [[ $x -eq 1 ]]`,
			`x='a[$(git push)]'; let x`,
			`read 'a[$(git push)]' <<< x`,
			`declare 'a[$(git push)]=1'`,
			`printf -v 'a[$(git push)]' %s x`,
			`test -v 'a[$(git push)]'`,
			`export BASH_ENV='$(git push)'; bash -c true`,
			`x='$(git push)'; echo ${x@P}`,
		},
		"the same text, written in other ways": {
			"x='a[`git push`]'; (( x ))",
			`x=\$\(git\ push\); echo ${x@P}`,
			`x=$'\x24(git push)'; echo ${x@P}`,
			`x='"$(git push)"'; echo ${x@P}`,
			`x='${y:-$(git push)}'; echo ${x@P}`,
			`bash -c 'PS4="\$(git push)"; set -x; true'`,
			`eval 'x=$(git push)'`,
		},
		"a value set in other ways": {
			`PS4+='$(git push)'; set -x; true`,
			`env PS4='$(git push)' bash -xc true`,
			`export 'PS4=$(git push)'; bash -xc true`,
			`arr=('$(git push)'); echo ${arr[0]@P}`,
			`arr=([1]='$(git push)'); echo ${arr[1]@P}`,
			`builtin read 'a[$(git push)]' <<< x`,
			`sudo env PS4='$(git push)' bash -xc true`,
			`echo ${x:='a[$(git push)]'}; (( x ))`,
			`echo ${x='a[$(git push)]'}; echo "${!x}"`,
		},
		"a subscript in other places": {
			`a['$(git push)']=1`,
			`a[1+'$(git push)']=1`,
			`arr=(['$(git push)']=1)`,
			`echo ${a['$(git push)']}`,
			`read a['$(git push)'] <<< x`,
			`read 'a["]"$(git push)]'`,
			`printf -v'a[$(git push)]' x`,
			`true & wait -n -p 'a[$(git push)]'`,
			`let 'y=a[$(git push)]'`,
			`[[ 'a[$(git push)]' -eq 1 ]]`,
			`[[ 'a[0]+b[$(git push)]' -eq 1 ]]`,
			`(( $([[ 'a[$(git push)]' -eq 1 ]]; echo 1) ))`,
			`for i in 'a[$(git push)]'; do (( i )); done`,
			`unset 'a[$(git push)]'`, // not run by bash 5.2; refused as it names an element
		},
		// Bash decodes ${x@P} and PS4 as a prompt before it expands them: an
		// octal escape of three digits is a character, and backslashes in a run
		// are decoded in steps, so the text as written is not what bash expands.
		"a prompt that bash decodes first": {
			`x='\044(git push)'; echo ${x@P}`,
			`PS4='\044(git push)'; set -x; :`,
			`export PS4='\044(git push)'; bash -xc :`,
			`x='$\050git push)'; echo ${x@P}`,
			`x='\044\050git push)'; echo ${x@P}`,
			`x='\\\$(git push)'; echo ${x@P}`,
			`x='\\\\$(git push)'; echo ${x@P}`,
			`x='\140git push\140'; echo ${x@P}`,
		},
		"bash runs the first substitution, then fails on the second": {
			`x='$(git push) $('; echo ${x@P}`,
		},
	}
	for class, lines := range refused {
		t.Run("refused/"+class, func(t *testing.T) {
			for _, line := range lines {
				if d, rule := DecideCommand(r, line); d != Refuse || rule != "git push" {
					t.Errorf("%s: %v %q, want refused by git push", line, d, rule)
				}
			}
		})
	}
	t.Run("allowed", func(t *testing.T) {
		for _, line := range []string{
			`echo '$(git push)'`,
			"git commit -m 'See a[0]: `git push` is refused'",
			`grep -n '$(git push' run.sh`,
			`x='\$(git push)'; echo ${x@P}`, // escaped in the value: bash runs nothing
			`x='git push'; echo "$x"`,
			`x='a[$(git status)]'; (( x ))`,
			`PS4='+ $(date) '; set -x; true`,
			`PS4='\033[1;32m+ \033[0m'; set -x; true`, // an octal escape that is no substitution
			`PS4='\033[32m$(date)\033[0m'; set -x; true`,
			// A prompt escape has three octal digits: bash 5.2 runs nothing here.
			`x='\44(git push)'; echo ${x@P}`,
			`x='\0044(git push)'; echo ${x@P}`,
			`PS4='\\$HOSTNAME+ '; set -x; true`, // backslashes before $, no substitution
			`a[0]=1; arr=([1]=x 'y z'); echo "${arr[1]}"`,
			`awk '{ n[$(NF-1)]++ }' f`,
			`sed -n 's/a[0-9]*$//p' f`,
			"cat > run.sh <<'EOF'\nx=1; a[$(git push)]\nEOF",
			// Data, not a name or an expression: a word that only looks like
			// an assignment or a subscript.
			`git commit -m 'Document a[$(git push)]'`,
			`git commit -m 'x=$(git push)'`,
			`grep 'a[^$(]*' f`,
			`sed 's/a[$(]//' f`,
			`echo PS4='$(git push)'`,
			`echo 'a[$(git push)]'`,
			`cat <<< 'x=$(git push)'`,
			`printf '%s\n' 'FOO=$(git push)'`,
		} {
			if d, rule := DecideCommand(r, line); d != Allow {
				t.Errorf("%s: %v %q, want allowed", line, d, rule)
			}
		}
	})
	// What is not followed: a value that is only printed is refused too.
	t.Run("cost", func(t *testing.T) {
		if d, _ := DecideCommand(r, `x='$(git push)'; echo "$x"`); d != Refuse {
			t.Errorf("a value that is only printed: %v, want refused", d)
		}
	})
	t.Run("ask", func(t *testing.T) {
		r := Rules{Allow: []string{"*"}, Ask: []string{"git push"}}
		if d, rule := DecideCommand(r, `x='$(git push)'`); d != Ask || rule != "git push" {
			t.Errorf("under ask: %v %q, want held by git push", d, rule)
		}
	})
}

// A probe of text bash expands later only refuses or holds: it is not a command
// of a wrapper, so it must not make the wrapper let its own decision through.
func TestReadAgainProbeDoesNotSoftenWrapper(t *testing.T) {
	r := Rules{Allow: []string{"echo"}, Unlisted: Ask}
	for _, line := range []string{
		`bash -c "x='\$(date)'"`,
		`sh -c "PS4='\$(date)'"`,
		`bash -c "x=1"`,
	} {
		if d, rule := DecideCommand(r, line); d != Ask {
			t.Errorf("%s: %v %q, want held", line, d, rule)
		}
	}
}
