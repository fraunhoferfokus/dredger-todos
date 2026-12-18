// Edit this file, as it is a specific for your service
package subscribers

import (
	"dredgerTodos/entities"
	"dredgerTodos/usecases/messages"
)

func DoReceiveDeleteToDo(data entities.MsgDeleteToDo) {
	// call your business logic here, e.g. located in usecases.*
	messages.DeleteTodoMsg(data.Label, data.Id)
}
