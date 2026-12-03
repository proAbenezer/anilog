## Anilog - personal anime watchlist tracker api 

- Database model 
 
   # users 
   - ID pk string  
   - Name string 
   - Username  string 
   - Password int
   - email string 
   - timestamp date 
   
  # anime 
  - ID pk string 
  - Title string
  - Synopsis string 
  - EpisdoeCount 
  - relase date
  - studio 
  # watchlist
  - ID pk string 
  - Created At
  - Status int 
  - Anime fg key 
  - User - fg key 
  # Reviews 
  - ID pk string 
  - Author Users fg
  - Content String
  - Upvote int 


