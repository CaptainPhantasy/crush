Get stdout/stderr from a background shell by ID; set wait=true to block until completion.

<usage>
- Provide the shell ID returned from a background bash execution
- Returns the current stdout and stderr output
- Indicates whether the shell has completed execution
- Set wait=true to block until the shell completes or the request context is done
</usage>

<features>
- View output from running background processes
- Check if background process has completed
- Get cumulative output from process start
- Optionally wait for process completion (returns early on context cancel)
</features>

<errors>
- `session not found` → Background job has already completed or was never started → The shell ID is invalid. Check previous `bash` tool responses that returned a `shell_id`. The job may have finished and been cleaned up.
- `job already terminated` → Process already exited → Read whatever output was captured. No further action needed.
</errors>

<tips>
- Use this to monitor long-running processes
- Check the 'done' status to see if process completed
- Can be called multiple times to view incremental output
- Use wait=true when you need the final output and exit status (or current output if the request cancels)
</tips>
