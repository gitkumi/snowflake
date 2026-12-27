export default {
  fetch(request) {
    const { pathname, search } = new URL(request.url)
    return Response.redirect(`https://snowflake.zerousers.com${pathname}${search}`, 301)
  },
}
