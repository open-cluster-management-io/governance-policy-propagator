// Copyright Contributors to the Open Cluster Management project

package policystatus

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"

	policiesv1 "open-cluster-management.io/governance-policy-propagator/api/v1"
	"open-cluster-management.io/governance-policy-propagator/controllers/common"
)

func TestPolicyStatusPredicateDelete(t *testing.T) {
	predicate := policyStatusPredicate()

	replicatedPolicy := &policiesv1.Policy{
		ObjectMeta: metav1.ObjectMeta{
			Labels: map[string]string{common.RootPolicyLabel: "default.example-policy"},
		},
	}
	rootPolicy := &policiesv1.Policy{}

	if !predicate.Delete(event.DeleteEvent{Object: replicatedPolicy}) {
		t.Error("expected a replicated Policy delete to enqueue the root Policy status")
	}

	if predicate.Delete(event.DeleteEvent{Object: rootPolicy}) {
		t.Error("expected a root Policy delete not to enqueue the root Policy status")
	}
}
