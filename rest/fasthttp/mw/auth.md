# Kvadra ID middleware for FastHTTP

## What is it?

It's a middleware for checking an access token in Kvadra ID and getting UserID using gRPC.

## Usage

You need to create a kvadraid.AuthInfo and provide it in the middleware.

Settings of middleware:

- RequestID. Your request ID for monitoring.
- AuthURL. URL of Kvadra ID service.
- TokenLocation. A place where your access token will be searched. Use package consts: HEADER, COOKIES, QUERY, PARAM.
- AuthScheme. Using only in headers. Default: Bearer
- FieldName. Using only in cookies, query and param. Used as name of cookie, query parameter or route parameter

Also you need to provide logger and gRPC connection.

## Example

If you use FastHTTP, then you know what you are doing. You don't need examples.
You are a sigma already. 

Also, you can check [Fiber README.md](../../../nitki/middlewares/auth/README.md)

## Embed authCheck to your middleware

If you need more control over authCheck, you can embed it to your middleware.

As an example, you can use implementation of kvadraid.Middleware.Get(). It's a middleware that uses authCheck.
