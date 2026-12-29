package stl

// This file defines functions to emit STL ASCII files.

import (
	"fmt"
	"io"
	"strings"
)

const defaultName = "unnamed"

func writeSolidASCII(w io.Writer, solid *Solid) error {
	name := solid.Name
	if strings.TrimSpace(name) == "" {
		// ensure there is always a name behind "solid" and "end solid"
		name = defaultName
	}
	name = escapeName(name)

	var writeErr error
	_, writeErr = w.Write([]byte("solid " + name))
	if writeErr != nil {
		return writeErr
	}
	for _, triangle := range solid.Triangles {
		writeErr = writeTriangleASCII(w, &triangle)
		if writeErr != nil {
			return writeErr
		}
	}
	_, writeErr = w.Write([]byte("\nendsolid " + name + "\n"))
	if writeErr != nil {
		return writeErr
	}
	return nil
}

func escapeName(name string) string {
	name = strings.ReplaceAll(name, "\r", "\\r")
	name = strings.ReplaceAll(name, "\n", "\\n")
	return name
}

func writeTriangleASCII(w io.Writer, t *Triangle) error {
	var err error
	_, err = w.Write([]byte("\nfacet normal "))
	if err != nil {
		return err
	}
	err = writePointString(w, &(t.Normal))
	if err != nil {
		return err
	}
	_, err = w.Write([]byte("\n  outer loop"))
	if err != nil {
		return err
	}
	for i := range 3 {
		_, err = w.Write([]byte("\n    vertex "))
		if err != nil {
			return err
		}
		err = writePointString(w, &(t.Vertices[i]))
		if err != nil {
			return err
		}
	}
	_, err = w.Write([]byte("\n  endloop\nendfacet"))
	if err != nil {
		return err
	}
	return nil
}

func writePointString(w io.Writer, p *Vec3) error {
	// %v is the easiest way I know to write floats as compact as possible
	_, err := fmt.Fprintf(w, "%v %v %v", p[0], p[1], p[2])
	return err
}
