This document describes some of the architectural points we are considering to reduce run time errors in Flutter. 

## 1. Enforcing null safety
Currently some of the variables are allowing null values. We try to remove these cases and have non nullable variable declarations in all possible places. This avoids unexpected null-pointers 
Ex. While creating Model Classes instances, we can create empty valued variables like empty strings/ empty arrays and create instead with null values. 

## 2.1 Moving the JSON serialization & deserialization into the Model Classes
Creating Model classes from Json strings is happening in business logic which can result in run time errors if we are passing a wrong string. By moving the serialization & deserialization into the Model Classes we can do the try-catch properly and return the objects. 

## 2.2 More responsibility to Repository classes
By making Repository classes providing the CRUD (Create, Read, Update & Delete) style operations, they can handle all runtime errors with in them without bleeding the errors into business logic 

## 3. Enforcing Try-Catch blocks, make them first class citizens
There are few places which are not covered by Try-Catch blocks, they are propegating the erros to callers. 
Want to enforce Try-Catch blocks as first class citizens and making sure the code is doing the proper error checks with all the errors we get into (especially the re-used code like utils)

## 4. Need to explore runZonedGuarded  ( https://api.flutter.dev/flutter/dart-async/runZonedGuarded.html )
Similar to Error boundaries in React, looks like we can use runZonedGuarded. With this the un-expected errors that occur in widgets are stopped there instead passing to parents and causing freezes/ crashes. 

