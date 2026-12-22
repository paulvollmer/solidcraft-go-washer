package washer

import (
	"fmt"
	"math"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go-materials/metals"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/commands/material"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"

	solidcraftgowasher "github.com/paulvollmer/solidcraft-go-washer"
)

// Spec is one plain washer. Sizes are millimetres.
// Chamfer is the 45 degree leg on the outer edge of the +Z face.
// Zero leaves that edge sharp.
type Spec struct {
	// Description is the catalog label stored in the document metadata.
	Description string

	// InsideDiameter is the hole, d1.
	InsideDiameter float64

	// OutsideDiameter is the outside diameter, d2.
	OutsideDiameter float64

	// Thickness is the washer thickness, h.
	Thickness float64

	// Chamfer is the bevel leg. Zero means no chamfer.
	Chamfer float64
}

// WasherGeneric builds a washer centred on the origin. The axis is Z.
// The mid-plane is Z = 0. A positive Chamfer bevels only the outer
// circle on the +Z face.
func WasherGeneric(spec Spec) *design.Design {
	steel := metals.Steel1045()
	half := spec.Thickness / 2
	const body = "washer"

	part := design.NewDesign().
		DocumentMetadataSet(document.MetadataSet{
			Values: map[string]any{
				"description": fmt.Sprintf("Washer %s", spec.Description),
				"revision":    solidcraftgowasher.Version,
			},
		}).
		MaterialCreate(steel)

	part = addWasher(part, body, spec.OutsideDiameter, spec.InsideDiameter, -half, spec.Thickness, spec.Chamfer)

	part.MaterialAssign(material.Assign{
		Bodies:   sc.Names(body),
		Material: steel.Name,
	})

	return part
}

// addWasher makes a disc along Z and cuts the bore through this body only.
// A positive chamfer bevels the outer edge of the top face.
func addWasher(part *design.Design, body string, od, id, z, height, chamfer float64) *design.Design {
	const over = 0.2

	part = part.
		SolidCylinder(solid.Cylinder{
			Name:     body + "-stock",
			BodyName: body,
			Base:     sc.Pt3MM(0, 0, z),
			Diameter: sc.MM(od),
			Height:   sc.MM(height),
		}).
		SolidCylinder(solid.Cylinder{
			Name:      body + "-bore",
			Base:      sc.Pt3MM(0, 0, z-over),
			Diameter:  sc.MM(id),
			Height:    sc.MM(height + 2*over),
			Operation: solid.OperationCut,
			Targets:   sc.Names(body),
		})

	if chamfer <= 0 {
		return part
	}

	return part.SolidChamfer(solid.Chamfer{
		Name:     body + "-chamfer",
		Body:     body,
		Distance: sc.MM(chamfer),
		Edges:    []sc.Edge{outerTopEdge(od, z+height)},
	})
}

// outerTopEdge picks one point on the outer circular edge, off the cylinder seam.
func outerTopEdge(od, z float64) sc.Edge {
	const ang = math.Pi / 4
	r := od / 2
	return sc.Pt3MM(r*math.Cos(ang), r*math.Sin(ang), z)
}
