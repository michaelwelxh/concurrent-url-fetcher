import express, { Request, Response } from "express"; // import Express and HTTP request/response types
import { z } from "zod";                              // import zed

const app = express();      // create the express eapplication

app.use(express.json()); // parese incoming JSON request bodies 

const UserSchema = z.object({                                                             // defines the expected structure of a user
  name: z.string(),
  age: z.number().int().positive(),
});

type UserResponse = {                                                                     // defines the TypeScript type of a successful response.
  message: string;
  user: z.infer<typeof UserSchema>;
};

app.post("/users", (req: Request, res: Response<UserResponse | { error: string }>) => {   // creates POST /users and types the request/response
  const result = UserSchema.safeParse(req.body);

  if (!result.success) {                                                                 // Checks whether validation failed.
    return res.status(400).json({error: result.error.message});
  }

  const response: UserResponse = {                                                       // creates a successful response using the UserResponse type
    message: "User created",
    user: result.data
  };

  return res.status(201).json(response);                                                  // returns HTTP 201 with the validated user
});

app.listen(3000, () => {                                                                   // Starts the HTTP server on port 3000
  console.log("Server running on http://localhost:3000");                                 // Logs the server address
});