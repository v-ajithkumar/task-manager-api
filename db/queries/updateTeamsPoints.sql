-- name: AddTeamPoints :exec
UPDATE teams
SET team_point = team_point + @points
WHERE team_id = @team_id;