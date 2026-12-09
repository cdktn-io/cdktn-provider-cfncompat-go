// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package autoscalingupdatepolicy

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-cfncompat-go/cfncompat/v2/jsii"

	"github.com/cdktn-io/cdktn-provider-cfncompat-go/cfncompat/v2/autoscalingupdatepolicy/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AutoscalingUpdatePolicyRollingUpdateOutputReference interface {
	cdktn.ComplexObject
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	MaxBatchSize() *float64
	SetMaxBatchSize(val *float64)
	MaxBatchSizeInput() *float64
	MinInstancesInService() *float64
	SetMinInstancesInService(val *float64)
	MinInstancesInServiceInput() *float64
	PauseTime() *string
	SetPauseTime(val *string)
	PauseTimeInput() *string
	SuspendProcesses() *[]*string
	SetSuspendProcesses(val *[]*string)
	SuspendProcessesInput() *[]*string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktn.IResolvable
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	ResetMaxBatchSize()
	ResetMinInstancesInService()
	ResetPauseTime()
	ResetSuspendProcesses()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for AutoscalingUpdatePolicyRollingUpdateOutputReference
type jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) MaxBatchSize() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maxBatchSize",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) MaxBatchSizeInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maxBatchSizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) MinInstancesInService() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minInstancesInService",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) MinInstancesInServiceInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minInstancesInServiceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) PauseTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pauseTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) PauseTimeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pauseTimeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) SuspendProcesses() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"suspendProcesses",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) SuspendProcessesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"suspendProcessesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewAutoscalingUpdatePolicyRollingUpdateOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) AutoscalingUpdatePolicyRollingUpdateOutputReference {
	_init_.Initialize()

	if err := validateNewAutoscalingUpdatePolicyRollingUpdateOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-cfncompat.autoscalingUpdatePolicy.AutoscalingUpdatePolicyRollingUpdateOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewAutoscalingUpdatePolicyRollingUpdateOutputReference_Override(a AutoscalingUpdatePolicyRollingUpdateOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-cfncompat.autoscalingUpdatePolicy.AutoscalingUpdatePolicyRollingUpdateOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetMaxBatchSize(val *float64) {
	if err := j.validateSetMaxBatchSizeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maxBatchSize",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetMinInstancesInService(val *float64) {
	if err := j.validateSetMinInstancesInServiceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minInstancesInService",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetPauseTime(val *string) {
	if err := j.validateSetPauseTimeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"pauseTime",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetSuspendProcesses(val *[]*string) {
	if err := j.validateSetSuspendProcessesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"suspendProcesses",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := a.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := a.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		a,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := a.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		a,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := a.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		a,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := a.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		a,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := a.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		a,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := a.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := a.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		a,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ResetMaxBatchSize() {
	_jsii_.InvokeVoid(
		a,
		"resetMaxBatchSize",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ResetMinInstancesInService() {
	_jsii_.InvokeVoid(
		a,
		"resetMinInstancesInService",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ResetPauseTime() {
	_jsii_.InvokeVoid(
		a,
		"resetPauseTime",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ResetSuspendProcesses() {
	_jsii_.InvokeVoid(
		a,
		"resetSuspendProcesses",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := a.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		a,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyRollingUpdateOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

