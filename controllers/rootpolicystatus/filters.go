// Copyright Contributors to the Open Cluster Management project

package policystatus

import (
	"context"

	"github.com/go-logr/logr"
	clusterv1beta1 "open-cluster-management.io/api/cluster/v1beta1"
	appsv1 "open-cluster-management.io/multicloud-operators-subscription/pkg/apis/apps/placementrule/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	policiesv1 "open-cluster-management.io/governance-policy-propagator/api/v1"
	"open-cluster-management.io/governance-policy-propagator/controllers/common"
)

// policyStatusPredicate will filter out all policy events except for updates where the generation is the same, which
// implies the status has been updated. If the generation changes, the main policy controller will handle it.
func policyStatusPredicate() predicate.Funcs {
	return predicate.Funcs{
		// Creations are handled by the main policy controller.
		CreateFunc: func(_ event.CreateEvent) bool { return false },
		UpdateFunc: func(e event.UpdateEvent) bool {
			//nolint:forcetypeassert
			oldPolicy := e.ObjectOld.(*policiesv1.Policy)
			//nolint:forcetypeassert
			updatedPolicy := e.ObjectNew.(*policiesv1.Policy)

			// If there was an update and the generation is the same, the status must have changed.
			return oldPolicy.Generation == updatedPolicy.Generation
		},
		// The main controller handles root Policy deletes. This controller handles replicated deletes.
		DeleteFunc: func(e event.DeleteEvent) bool {
			return e.Object.GetLabels()[common.RootPolicyLabel] != ""
		},
	}
}

// mapBindingToPolicies maps a placementBinding to all the Policies in its policies list.
func mapBindingToPolicies(l logr.Logger, c client.Client) handler.MapFunc {
	return func(ctx context.Context, object client.Object) []reconcile.Request {
		log := l.WithValues(
			"placementBinding", object.GetName(),
			"namespace", object.GetNamespace())

		log.V(2).Info("Processing reconcile request for placement binding")

		//nolint:forcetypeassert
		pb := object.(*policiesv1.PlacementBinding)

		requests := common.GetPoliciesInPlacementBinding(ctx, c, pb)

		log.V(2).Info("Generated policy reconcile requests from placement binding",
			"requestCount", len(requests))

		return requests
	}
}

// mapRuleToPolicies maps a PlacementRule to all the Policies in its policies list.
func mapRuleToPolicies(l logr.Logger, c client.Client) handler.MapFunc {
	return func(ctx context.Context, object client.Object) []reconcile.Request {
		log := l.WithValues(
			"placementRule", object.GetName(),
			"namespace", object.GetNamespace())

		log.V(2).Info("Processing reconcile request for placement rule")

		//nolint:forcetypeassert
		pr := object.(*appsv1.PlacementRule)

		result, err := common.GetRootPolicyRequests(ctx, c, pr.GetNamespace(), pr.GetName(), common.PlacementRule)
		if err != nil {
			log.Error(err, "Failed to get root policy requests for placement rule")

			return nil
		}

		return result
	}
}

// mapDecisionToPolicies maps a PlacementDecision to all the Policies in its policies list.
func mapDecisionToPolicies(l logr.Logger, c client.Client) handler.MapFunc {
	return func(ctx context.Context, object client.Object) []reconcile.Request {
		log := l.WithValues(
			"placementDecision", object.GetName(),
			"namespace", object.GetNamespace())

		log.V(2).Info("Processing reconcile request for placement decision")

		pd := object.(*clusterv1beta1.PlacementDecision)
		placementName := pd.GetLabels()["cluster.open-cluster-management.io/placement"]

		result, err := common.GetRootPolicyRequests(ctx, c, pd.GetNamespace(), placementName, common.Placement)
		if err != nil {
			log.Error(err, "Failed to get root policy requests for placement decision",
				"placementName", placementName)

			return nil
		}

		return result
	}
}
