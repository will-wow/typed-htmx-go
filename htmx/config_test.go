package htmx_test

import (
	"fmt"
	"time"

	"github.com/will-wow/typed-htmx-go/htmx/hxconfig"
	"github.com/will-wow/typed-htmx-go/htmx/swap"
)

// ExampleHX_Config shows the default values, which can be omitted in normal use.
func ExampleHX_Config() {
	config := hx.Config(hxconfig.New().
		HistoryEnabled(true).
		HistoryCacheSize(10).
		RefreshOnHistoryMiss(false).
		DefaultSwapStyle(swap.InnerHTML).
		DefaultSwapDelay(0).
		DefaultSettleDelay(20 * time.Millisecond).
		IncludeIndicatorStyles(true).
		IndicatorClass("htmx-indicator").
		RequestClass("htmx-request").
		AddedClass("htmx-added").
		SettlingClass("htmx-settling").
		SwappingClass("htmx-swapping").
		AllowEval(true).
		AllowScriptTags(true).
		InlineScriptNonce("nonce").
		AttributesToSettle([]string{"foo"}).
		WSReconnectDelay("full-jitter").
		WSBinaryType("blob").
		DisableSelector("[hx-disable], [data-hx-disable]").
		WithCredentials(false).
		Timeout(time.Second). // Default is 0, this is an example
		ScrollBehavior(hxconfig.ScrollBehaviorSmooth).
		DefaultFocusScroll(false).
		GetCacheBusterParam(false).
		GlobalViewTransitions(false).
		MethodsThatUseUrlParams([]hxconfig.HTTPMethod{hxconfig.MethodGet}).
		SelfRequestsOnly(false).
		IgnoreTitle(false).
		ScrollIntoViewOnBoost(true).
		TriggerSpecsCache("cacheObject"), // Default is nil, this is an example
	)

	fmt.Println(config)

	// output: content='{"addedClass":"htmx-added","allowEval":true,"allowScriptTags":true,"attributesToSettle":["foo"],"defaultFocusScroll":false,"defaultSettleDelay":20,"defaultSwapDelay":0,"defaultSwapStyle":"innerHTML","disableSelector":"[hx-disable], [data-hx-disable]","getCacheBusterParam":false,"globalViewTransitions":false,"historyCacheSize":10,"historyEnabled":true,"ignoreTitle":false,"includeIndicatorStyles":true,"indicatorClass":"htmx-indicator","inlineScriptNonce":"nonce","methodsThatUseUrlParams":["get"],"refreshOnHistoryMiss":false,"requestClass":"htmx-request","scrollBehavior":"smooth","scrollIntoViewOnBoost":true,"selfRequestsOnly":false,"settlingClass":"htmx-settling","swappingClass":"htmx-swapping","timeout":1000,"triggerSpecsCache":"cacheObject","withCredentials":false,"wsBinaryType":"blob","wsReconnectDelay":"full-jitter"}'
}

func ExampleHX_Config_v2() {
	config := hx.Config(hxconfig.New().
		InlineStyleNonce("nonce").
		ScrollBehavior(hxconfig.ScrollBehaviorInstant).
		DisableInheritance(true).
		AllowNestedOobSwaps(false).
		HistoryRestoreAsHxRequest(false).
		ReportValidityOfForms(true),
	)

	fmt.Println(config)

	// output: content='{"allowNestedOobSwaps":false,"disableInheritance":true,"historyRestoreAsHxRequest":false,"inlineStyleNonce":"nonce","reportValidityOfForms":true,"scrollBehavior":"instant"}'
}

func ExampleHX_Config_responseHandling() {
	//nolint:exhaustruct_v5
	config := hx.Config(hxconfig.New().
		ResponseHandling([]hxconfig.ResponseHandling{
			{Code: "204", Swap: false},
			{Code: "[23]..", Swap: true},
			{Code: "422", Swap: true, Target: "#errors", SwapOverride: swap.OuterHTML},
			{Code: "[45]..", Swap: false, Error: true},
		}),
	)

	fmt.Println(config)

	// output: content='{"responseHandling":[{"code":"204","swap":false},{"code":"[23]..","swap":true},{"code":"422","swap":true,"target":"#errors","swapOverride":"outerHTML"},{"code":"[45]..","swap":false,"error":true}]}'
}

func ExampleHX_Config_v1() {
	//nolint:staticcheck // Only works in htmx 1.x.
	config := hx.Config(hxconfig.New().UseTemplateFragments(true))

	fmt.Println(config)

	// output: content='{"useTemplateFragments":true}'
}
