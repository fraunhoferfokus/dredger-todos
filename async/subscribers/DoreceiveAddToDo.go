// Edit this file, as it is a specific for your service
package subscribers

import (
	"dredgerTodos/entities"
	"dredgerTodos/usecases/messages"
)

func DoReceiveAddToDo(data entities.MsgAddToDo) {
	// call your business logic here, e.g. located in usecases.*
	messages.AddTodoMsg(data.Label, data.Task)
}
