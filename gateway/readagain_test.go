package gateway

import "testing"

// Bash expands some quoted text again after the line that holds it (#560).
// Every refused line here was run in bash 5.2 with a harmless command in place
// of the forbidden one, and bash ran it.
func TestForbiddenSeesTextBashExpandsAgain(t *testing.T) {
	r := Rules{Allow: []string{"*"}, Forbid: []string{"git push"}, Unlisted: Ask}
	for _, line := range []string{
		// The lines of the issue.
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
		// The same text, written in other ways.
		"x='a[`git push`]'; (( x ))",
		`x=\$\(git\ push\); echo ${x@P}`,
		`x=$'\x24(git push)'; echo ${x@P}`,
		`x='"$(git push)"'; echo ${x@P}`,
		`x='${y:-$(git push)}'; echo ${x@P}`,
		`bash -c 'PS4="\$(git push)"; set -x; true'`,
		// A value set in other ways.
		`PS4+='$(git push)'; set -x; true`,
		`env PS4='$(git push)' bash -xc true`,
		`export 'PS4=$(git push)'; bash -xc true`,
		`arr=('$(git push)'); echo ${arr[0]@P}`,
		`arr=([1]='$(git push)'); echo ${arr[1]@P}`,
		// A subscript in other places.
		`a['$(git push)']=1`,
		`a[1+'$(git push)']=1`,
		`arr=(['$(git push)']=1)`,
		`echo ${a['$(git push)']}`,
		`read a['$(git push)'] <<< x`,
		`read 'a["]"$(git push)]'`,
		`printf -v'a[$(git push)]' x`,
		`let 'y=a[$(git push)]'`,
		`[[ 'a[$(git push)]' -eq 1 ]]`,
		`[[ 'a[0]+b[$(git push)]' -eq 1 ]]`,
		`for i in 'a[$(git push)]'; do (( i )); done`,
		// Bash runs the first substitution, then fails on the second.
		`x='$(git push) $('; echo ${x@P}`,
	} {
		if d, rule := DecideCommand(r, line); d != Refuse || rule != "git push" {
			t.Errorf("%s: %v %q, want refused by git push", line, d, rule)
		}
	}
	for _, line := range []string{
		`echo '$(git push)'`,
		"git commit -m 'See a[0]: `git push` is refused'",
		`grep -n '$(git push' run.sh`,
		`x='\$(git push)'; echo ${x@P}`, // escaped in the value: bash runs nothing
		`x='git push'; echo "$x"`,
		`x='a[$(git status)]'; (( x ))`,
		`PS4='+ $(date) '; set -x; true`,
		`a[0]=1; arr=([1]=x 'y z'); echo "${arr[1]}"`,
		`awk '{ n[$(NF-1)]++ }' f`,
		`sed -n 's/a[0-9]*$//p' f`,
		"cat > run.sh <<'EOF'\nx=1; a[$(git push)]\nEOF",
	} {
		if d, rule := DecideCommand(r, line); d != Allow {
			t.Errorf("%s: %v %q, want allowed", line, d, rule)
		}
	}
	// What is not followed: a value that is only printed is refused too.
	if d, _ := DecideCommand(r, `x='$(git push)'; echo "$x"`); d != Refuse {
		t.Errorf("a value that is only printed: %v, want refused", d)
	}
	r = Rules{Allow: []string{"*"}, Ask: []string{"git push"}}
	if d, rule := DecideCommand(r, `x='$(git push)'`); d != Ask || rule != "git push" {
		t.Errorf("under ask: %v %q, want held by git push", d, rule)
	}
}
