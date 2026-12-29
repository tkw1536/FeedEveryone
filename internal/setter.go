//spellchecker:words internal
package internal

//spellchecker:words encoding json gorm datatypes
import (
	"encoding/json"
	"fmt"

	"gorm.io/datatypes"
)

func SetJSONData[T any](elem *datatypes.JSONType[T], value T) error {
	bytes, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON data: %w", err)
	}
	if err := elem.UnmarshalJSON(bytes); err != nil {
		return fmt.Errorf("failed to unmarshal JSON data: %w", err)
	}
	return nil
}
