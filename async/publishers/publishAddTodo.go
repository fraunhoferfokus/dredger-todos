// Edit this file, as it is a specific handler function for your service
package publishers

import (
	"dredgerTodos/async"
	"dredgerTodos/core/log"
	"dredgerTodos/entities"

	"encoding/json"
	"fmt"
)

func PublishAddTodo(v entities.MsgAddToDo) error {
	data, err := json.Marshal(v) // TODO adapt to contentType
	if err != nil {
		log.Debug().Any("MsgAddToDoObject", data).Msg("Marshalling error in PublishAddTodo")
		return fmt.Errorf("Marshalling error")
	}

	return async.NC.Publish("todos.addToDo", data)
}
