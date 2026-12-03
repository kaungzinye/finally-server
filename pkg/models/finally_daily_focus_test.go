// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"testing"

	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFinallyDailyFocusPermissions(t *testing.T) {
	focus := &FinallyDailyFocus{UserID: 1, Day: "2026-09-06"}

	t.Run("owner can read and update", func(t *testing.T) {
		owner := &user.User{ID: 1}
		canRead, maxPerm, err := focus.CanRead(nil, owner)
		require.NoError(t, err)
		assert.True(t, canRead)
		assert.Equal(t, int(PermissionAdmin), maxPerm)

		canUpdate, err := focus.CanUpdate(nil, owner)
		require.NoError(t, err)
		assert.True(t, canUpdate)
	})

	t.Run("another user is denied", func(t *testing.T) {
		other := &user.User{ID: 2}
		canRead, _, err := focus.CanRead(nil, other)
		require.NoError(t, err)
		assert.False(t, canRead)

		canUpdate, err := focus.CanUpdate(nil, other)
		require.NoError(t, err)
		assert.False(t, canUpdate)
	})

	t.Run("link share is rejected", func(t *testing.T) {
		share := &LinkSharing{ID: 1, ProjectID: 1}
		canRead, _, err := focus.CanRead(nil, share)
		assert.False(t, canRead)
		assert.True(t, user.IsErrMustNotBeLinkShare(err))

		canUpdate, err := focus.CanUpdate(nil, share)
		assert.False(t, canUpdate)
		assert.True(t, user.IsErrMustNotBeLinkShare(err))
	})
}
