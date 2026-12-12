// Command go-analyzer-no-value-construction-outside-parse-function runs the
// novalueconstructionoutsideparsefunction analyzer. Run it on the pattern ./... to
// read the module's own packages, test files among them.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function/novalueconstructionoutsideparsefunction"
	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

func main() {
	singlechecker.Main(novalueconstructionoutsideparsefunction.NewAnalyzer(structroles.NewAnalyzer(), provenfailures.NewAnalyzer()))
}
