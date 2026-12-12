/*
Copyright The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package rules

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Requirement is the approval one group of matches needs: the logins allowed to
// approve them, the rules they come from, and which of those logins approved.
//
// Matches are grouped by their effect approver list, so a repository-level list
// and a rule that narrows it are met independently: a go.mod directive needs the
// rule's reviewers even when the same pull request also changes error logs that
// the repository approvers cover.
type Requirement struct {
	// Approvers are the logins the policy allows to approve this group, in policy
	// order.
	Approvers []string
	// Rules are the names of the rules whose matches share Approvers, in the
	// order the matches introduce them.
	Rules []string
	// ApprovedBy are the Approvers that approved the pull request.
	ApprovedBy []string
	// Approved reports whether ApprovedBy reaches the configured minimum.
	Approved bool
}

// Verdict is the decision for one pull request.
type Verdict struct {
	// Matches are the protected lines the pull request adds.
	Matches []Match
	// Requirements has one entry per distinct approver list among the matched
	// rules, in the order the matches introduce them. Every entry must be
	// approved for the verdict to be approved.
	Requirements []Requirement
	// Minimum is the number of approvals each requirement asks for.
	Minimum int
	// Mode is the configured check behaviour.
	Mode string
	// Approved is true when there is nothing to protect or every requirement is
	// approved.
	Approved bool
}

// Evaluate decides whether matches are approved by approvers.
//
// Approvers are compared verbatim against the policy lists, because the lists
// carry the canonical casing of each GitHub login; this keeps the decision
// identical to the presubmit checker it replaces.
func (c *Checker) Evaluate(repoName string, matches []Match, approvers []string) (*Verdict, error) {
	repo := c.config.GetRepository(repoName)
	if repo == nil {
		return nil, fmt.Errorf("repository %s not found in config", repoName)
	}

	verdict := &Verdict{
		Matches: matches,
		Minimum: c.config.Settings.MinApprovals,
		Mode:    c.config.Settings.CheckBehavior.Mode,
	}

	if len(matches) == 0 {
		verdict.Approved = true
		return verdict, nil
	}

	index := map[string]int{}
	var pending []*Requirement
	for _, match := range matches {
		ruleApprovers := repo.ApproversFor(repo.Pattern(match.Pattern))
		key := approverKey(ruleApprovers)

		group, ok := index[key]
		if !ok {
			group = len(pending)
			index[key] = group
			pending = append(pending, &Requirement{Approvers: ruleApprovers})
		}
		if !slices.Contains(pending[group].Rules, match.Pattern) {
			pending[group].Rules = append(pending[group].Rules, match.Pattern)
		}
	}

	approved := true
	for _, requirement := range pending {
		seen := map[string]bool{}
		for _, approver := range approvers {
			if seen[approver] {
				continue
			}
			if slices.Contains(requirement.Approvers, approver) {
				seen[approver] = true
				requirement.ApprovedBy = append(requirement.ApprovedBy, approver)
			}
		}

		requirement.Approved = len(requirement.ApprovedBy) >= c.config.Settings.MinApprovals
		approved = approved && requirement.Approved
		verdict.Requirements = append(verdict.Requirements, *requirement)
	}
	verdict.Approved = approved

	return verdict, nil
}

// approverKey identifies a set of approvers regardless of the order they are
// listed in, so rules that list the same reviewers share one requirement.
func approverKey(approvers []string) string {
	sorted := append([]string(nil), approvers...)
	sort.Strings(sorted)
	return strings.Join(sorted, "\x00")
}
