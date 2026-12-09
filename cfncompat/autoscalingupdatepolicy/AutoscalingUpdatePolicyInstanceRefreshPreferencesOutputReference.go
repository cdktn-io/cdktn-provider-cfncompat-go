// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package autoscalingupdatepolicy

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-cfncompat-go/cfncompat/v2/jsii"

	"github.com/cdktn-io/cdktn-provider-cfncompat-go/cfncompat/v2/autoscalingupdatepolicy/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference interface {
	cdktn.ComplexObject
	AlarmSpecification() AutoscalingUpdatePolicyInstanceRefreshPreferencesAlarmSpecificationOutputReference
	AlarmSpecificationInput() interface{}
	BakeTime() *float64
	SetBakeTime(val *float64)
	BakeTimeInput() *float64
	CheckpointDelay() *float64
	SetCheckpointDelay(val *float64)
	CheckpointDelayInput() *float64
	CheckpointPercentages() *[]*float64
	SetCheckpointPercentages(val *[]*float64)
	CheckpointPercentagesInput() *[]*float64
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
	InstanceWarmup() *float64
	SetInstanceWarmup(val *float64)
	InstanceWarmupInput() *float64
	InternalValue() interface{}
	SetInternalValue(val interface{})
	MaxHealthyPercentage() *float64
	SetMaxHealthyPercentage(val *float64)
	MaxHealthyPercentageInput() *float64
	MinHealthyPercentage() *float64
	SetMinHealthyPercentage(val *float64)
	MinHealthyPercentageInput() *float64
	ScaleInProtectedInstances() *string
	SetScaleInProtectedInstances(val *string)
	ScaleInProtectedInstancesInput() *string
	SkipMatching() interface{}
	SetSkipMatching(val interface{})
	SkipMatchingInput() interface{}
	StandbyInstances() *string
	SetStandbyInstances(val *string)
	StandbyInstancesInput() *string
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
	PutAlarmSpecification(value *AutoscalingUpdatePolicyInstanceRefreshPreferencesAlarmSpecification)
	ResetAlarmSpecification()
	ResetBakeTime()
	ResetCheckpointDelay()
	ResetCheckpointPercentages()
	ResetInstanceWarmup()
	ResetMaxHealthyPercentage()
	ResetMinHealthyPercentage()
	ResetScaleInProtectedInstances()
	ResetSkipMatching()
	ResetStandbyInstances()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference
type jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) AlarmSpecification() AutoscalingUpdatePolicyInstanceRefreshPreferencesAlarmSpecificationOutputReference {
	var returns AutoscalingUpdatePolicyInstanceRefreshPreferencesAlarmSpecificationOutputReference
	_jsii_.Get(
		j,
		"alarmSpecification",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) AlarmSpecificationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"alarmSpecificationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) BakeTime() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"bakeTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) BakeTimeInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"bakeTimeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) CheckpointDelay() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"checkpointDelay",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) CheckpointDelayInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"checkpointDelayInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) CheckpointPercentages() *[]*float64 {
	var returns *[]*float64
	_jsii_.Get(
		j,
		"checkpointPercentages",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) CheckpointPercentagesInput() *[]*float64 {
	var returns *[]*float64
	_jsii_.Get(
		j,
		"checkpointPercentagesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) InstanceWarmup() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"instanceWarmup",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) InstanceWarmupInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"instanceWarmupInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) MaxHealthyPercentage() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maxHealthyPercentage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) MaxHealthyPercentageInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maxHealthyPercentageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) MinHealthyPercentage() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minHealthyPercentage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) MinHealthyPercentageInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minHealthyPercentageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ScaleInProtectedInstances() *string {
	var returns *string
	_jsii_.Get(
		j,
		"scaleInProtectedInstances",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ScaleInProtectedInstancesInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"scaleInProtectedInstancesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) SkipMatching() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"skipMatching",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) SkipMatchingInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"skipMatchingInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) StandbyInstances() *string {
	var returns *string
	_jsii_.Get(
		j,
		"standbyInstances",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) StandbyInstancesInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"standbyInstancesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewAutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference {
	_init_.Initialize()

	if err := validateNewAutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-cfncompat.autoscalingUpdatePolicy.AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewAutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference_Override(a AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-cfncompat.autoscalingUpdatePolicy.AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetBakeTime(val *float64) {
	if err := j.validateSetBakeTimeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bakeTime",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetCheckpointDelay(val *float64) {
	if err := j.validateSetCheckpointDelayParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"checkpointDelay",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetCheckpointPercentages(val *[]*float64) {
	if err := j.validateSetCheckpointPercentagesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"checkpointPercentages",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetInstanceWarmup(val *float64) {
	if err := j.validateSetInstanceWarmupParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"instanceWarmup",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetMaxHealthyPercentage(val *float64) {
	if err := j.validateSetMaxHealthyPercentageParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maxHealthyPercentage",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetMinHealthyPercentage(val *float64) {
	if err := j.validateSetMinHealthyPercentageParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minHealthyPercentage",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetScaleInProtectedInstances(val *string) {
	if err := j.validateSetScaleInProtectedInstancesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"scaleInProtectedInstances",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetSkipMatching(val interface{}) {
	if err := j.validateSetSkipMatchingParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"skipMatching",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetStandbyInstances(val *string) {
	if err := j.validateSetStandbyInstancesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"standbyInstances",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) PutAlarmSpecification(value *AutoscalingUpdatePolicyInstanceRefreshPreferencesAlarmSpecification) {
	if err := a.validatePutAlarmSpecificationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAlarmSpecification",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetAlarmSpecification() {
	_jsii_.InvokeVoid(
		a,
		"resetAlarmSpecification",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetBakeTime() {
	_jsii_.InvokeVoid(
		a,
		"resetBakeTime",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetCheckpointDelay() {
	_jsii_.InvokeVoid(
		a,
		"resetCheckpointDelay",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetCheckpointPercentages() {
	_jsii_.InvokeVoid(
		a,
		"resetCheckpointPercentages",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetInstanceWarmup() {
	_jsii_.InvokeVoid(
		a,
		"resetInstanceWarmup",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetMaxHealthyPercentage() {
	_jsii_.InvokeVoid(
		a,
		"resetMaxHealthyPercentage",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetMinHealthyPercentage() {
	_jsii_.InvokeVoid(
		a,
		"resetMinHealthyPercentage",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetScaleInProtectedInstances() {
	_jsii_.InvokeVoid(
		a,
		"resetScaleInProtectedInstances",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetSkipMatching() {
	_jsii_.InvokeVoid(
		a,
		"resetSkipMatching",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ResetStandbyInstances() {
	_jsii_.InvokeVoid(
		a,
		"resetStandbyInstances",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (a *jsiiProxy_AutoscalingUpdatePolicyInstanceRefreshPreferencesOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

