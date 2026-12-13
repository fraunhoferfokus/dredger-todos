// Edit this file, as it is a specific handler function for your service
package publishers

import (
	"dredgerTodos/async"
	"dredgerTodos/core/log"
	"dredgerTodos/entities"

	"encoding/json"
	"fmt"
)

func PublishDeleteTodo(v entities.MsgDeleteToDo) error {
	data, err := json.Marshal(v) // TODO adapt to contentType
	if err != nil {
		log.Debug().Any("MsgDeleteToDoObject", data).Msg("Marshalling error in PublishDeleteTodo")
		return fmt.Errorf("Marshalling error")
	}

	return async.NC.Publish("todos.deleteToDo", data)
}
