// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package docs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"git.rob.mx/nidito/chinampa/pkg/errors"
	"git.rob.mx/nidito/chinampa/pkg/logger"
	"github.com/unrob/milpa/internal/repo"
)

var log = logger.Sub("documentation")

func DefaultFS(path string) (fs.FS, error) {
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}

	return root.FS(), nil
}

var OpenDir = DefaultFS

func FromQuery(query []string) ([]byte, error) {
	if err := repo.CheckPathSet(); err != nil {
		return []byte{}, err
	}

	if len(query) == 0 {
		return nil, fmt.Errorf("requesting docs help")
	}

	name := filepath.Join("docs", filepath.Join(query...))

	for _, path := range repo.Path {
		root, err := OpenDir(path)
		if err != nil {
			log.Debugf("Skipping %s/docs: %s", path, err)
			continue
		}

		log.Debugf("looking for doc at %s", path+"/"+name+".md")
		data, err := fs.ReadFile(root, name+".md")
		if err == nil {
			log.Debugf("found doc for %s", name+".md")
			return data, nil
		}

		log.Debugf("looking for index doc at %s", path+"/"+name+"/index.md")
		data, err = fs.ReadFile(root, filepath.Join(name, "index.md"))
		if err == nil {
			log.Debugf("found doc for %s", filepath.Join(name, "index.md"))
			return data, nil
		}

		_, statErr := fs.Stat(root, name)
		if statErr == nil {
			// If a matching folder or a file without extension exists error out.
			break
		}
	}

	return nil, errors.BadArguments{Msg: fmt.Sprintf("Missing topic named <%s.md> or <%s/index.md> in any of %s", name, name, strings.Join(repo.Path, ":"))}
}
