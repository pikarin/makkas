# Makkas

A personal income tax (PPh) reporting helper for Indonesian individuals that runs entirely on the user's own device.

## Language

### Distribution

**Release binary**:
The single file a user receives and runs as the application.
_Avoid_: Executable, app file, build, installer

**Data directory**:
The one folder that holds everything belonging to a user: their records, their settings, and their secret key. Backing it up backs up the user.
_Avoid_: Storage folder, app folder, data folder, home
