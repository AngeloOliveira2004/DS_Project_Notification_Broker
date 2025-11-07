## Architecture
![Architecture](docs/images/DS.png)

### Frontend
- React App that defines components to show the notification. Uses websocket with backend

### Database
- Postegres instance that stores all notification and user preferences

### Backend
- Subscribes all notifications types
- If needed, sends email
- Uses websocket with frontend for real time communication
- Stores all notifications it receives in the DB