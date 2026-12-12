package novalueconstructionoutsideparsefunction_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
	"github.com/ianflanagan1/go-facts-struct-roles/structroles"

	"github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function/novalueconstructionoutsideparsefunction"
)

// Fixtures live under testdata/src at dotted import paths, such as
// example.com/literal, so that they don't count as the standard library's.
// The fixtures under example.com are the project's own, and example.com/model
// declares the value types most of them build; other.org/thirdparty and
// other.org/tomlconfig stand for other modules.

func run(t *testing.T, pkgs ...string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), novalueconstructionoutsideparsefunction.NewAnalyzer(structroles.NewAnalyzer(), provenfailures.NewAnalyzer()), pkgs...)
}

func TestALiteralOfAValueTypeOutsideItsParseFunctionIsReported(t *testing.T) {
	run(t, "example.com/literal")
}

func TestAConversionToAValueTypeOutsideItsParseFunctionIsReported(t *testing.T) {
	run(t, "example.com/conversion")
}

func TestAnUntypedConstantGivenToAValueTypeIsReportedButAComparisonOrTypedConstantIsNot(t *testing.T) {
	run(t, "example.com/untypedconstant")
}

func TestAValueOfAnUnnamedTypeGivenToAValueTypeIsReported(t *testing.T) {
	run(t, "example.com/unnamedtype")
}

func TestAConstDeclarationInTheValueTypesOwnPackageIsNotReported(t *testing.T) {
	run(t, "example.com/constdecl")
}

func TestArithmeticThatMakesAValueTypeIsReported(t *testing.T) {
	run(t, "example.com/arithmetic")
}

func TestATypeArgumentHoldingAValueIsReportedWhereItsConstraintHasATypeTerm(t *testing.T) {
	run(t, "example.com/typeargument")
}

func TestAReflectCallGivenAValueIsReported(t *testing.T) {
	run(t, "example.com/reflectcall")
}

func TestAFunctionThatCantFailAndOnlyFillsALiteralOfAValueTypeIsReported(t *testing.T) {
	run(t, "example.com/literalhelper")
}

func TestAParseFunctionBuildsItsOwnTypeButNotAnotherTypes(t *testing.T) {
	run(t, "example.com/parsefunction")
}

func TestAZeroValueBesideAFailureIsNotReportedButAnyOtherResultIs(t *testing.T) {
	run(t, "example.com/zerobesidefailure")
}

func TestTypesThatArentValuesAreNotReported(t *testing.T) {
	run(t, "example.com/foreign")
}

func TestAValueWhoseParseFunctionIsUnexportedIsKnownToAnotherPackage(t *testing.T) {
	run(t, "example.com/crosspackage")
}

func TestAValueBuiltInATestFileIsReported(t *testing.T) {
	run(t, "example.com/testfiles")
}

func TestAConfigBuiltFromAnAlreadyParsedOneAndHelpersThatOnlyFillALiteralAreReported(t *testing.T) {
	run(t, "example.com/basicimporter/internal/config", "example.com/basicimporter/cmd/basicimporter")
}

// The standard library's packages here have no comment that analysistest
// would read as a want expectation, as runtime's and time's do.
func TestTheStandardLibrarysOwnCodeIsNotReported(t *testing.T) {
	run(t, "flag", "strconv")
}
