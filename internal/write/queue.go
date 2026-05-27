// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package write

import (
	"container/list"
)

type queue struct {
	list  *list.List
	limit int
}

func newQueue(limit int) *queue { _ = "STUB: not implemented"; return nil }

func (q *queue) push(batch *Batch) bool { _ = "STUB: not implemented"; return false }

func (q *queue) pop() *Batch { _ = "STUB: not implemented"; return nil }

func (q *queue) first() *Batch { _ = "STUB: not implemented"; return nil }

func (q *queue) isEmpty() bool { _ = "STUB: not implemented"; return false }
