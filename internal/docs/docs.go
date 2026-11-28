// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"git.rob.mx/nidito/chinampa/pkg/errors"
	"git.rob.mx/nidito/chinampa/pkg/logger"
	"github.com/unrob/milpa/internal/repo"
)

var log = logger.Sub("documentation")

func FromQuery(query []string) ([]byte, error) {
	if err := repo.CheckPathSet(); err != nil {
		return []byte{}, err
	}

	if len(query) == 0 {
		return nil, fmt.Errorf("requesting docs help")
	}

	name := filepath.Join("docs", filepath.Join(query...))

	for _, path := range repo.Path {
		root, err := os.OpenRoot(path)
		if err != nil {
			log.Debugf("Skipping %s/docs: %s", path, err)
			continue
		}

		log.Debugf("looking for doc at %s", path+"/"+name+".md")
		data, err := root.ReadFile(name + ".md")
		if err == nil {
			root.Close()
			log.Debugf("found doc for %s", name+".md")
			return data, nil
		}

		log.Debugf("looking for index doc at %s", path+"/"+name+"/index.md")
		data, err = root.ReadFile(filepath.Join(name, "index.md"))
		if err == nil {
			root.Close()
			log.Debugf("found doc for %s", filepath.Join(name, "index.md"))
			return data, nil
		}

		_, statErr := root.Stat(name)
		root.Close()
		if statErr == nil {
			break
		}
		// candidate, err := filepath.Abs(filepath.Join(path, "docs", queryString))
		// if err != nil {
		// 	log.Warnf("Skipping %s/docs/%s: %s", path, queryString, err)
		// 	continue
		// }

		// log.Debugf("looking for doc named %s", candidate)
		// if _, err := os.Lstat(candidate + ".md"); err == nil {
		// 	log.Debugf("found doc for %s", candidate)
		// 	return os.ReadFile(candidate + ".md")
		// }

		// if _, err := os.Lstat(candidate + "/index.md"); err == nil {
		// 	log.Debugf("found index doc for %s", candidate)
		// 	return os.ReadFile(candidate + "/index.md")
		// }

		// if _, err := os.Stat(candidate); err == nil {
		// 	break
		// }
	}

	return nil, errors.BadArguments{Msg: fmt.Sprintf("Missing topic named <%s.md> or <%s/index.md> in any of %s", name, name, strings.Join(repo.Path, ":"))}
}
