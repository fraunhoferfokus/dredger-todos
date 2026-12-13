// Edit this file, as it is a specific handler function for your service
package publishers

import (
	"dredgerTodos/async"
	"dredgerTodos/core/log"
	"dredgerTodos/entities"

	"encoding/json"
	"fmt"
)

func PublishDoneTodo(v entities.MsgDoneToDo) error {
	data, err := json.Marshal(v) // TODO adapt to contentType
	if err != nil {
		log.Debug().Any("MsgDoneToDoObject", data).Msg("Marshalling error in PublishDoneTodo")
		return fmt.Errorf("Marshalling error")
	}

	return async.NC.Publish("todos.doneToDo", data)
}
