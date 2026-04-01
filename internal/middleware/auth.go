package middleware
import(
"github.com/gin-gonic/gin"
"strings"
"os"
"net/http"
)
func Auth() gin.HandlerFunc{
	return func(c *gin.Context){
		authHeader:=c.GetHeader("Authorization")
		        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
            c.Abort()
            return
        }

        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
            c.Abort()
            return
        }
		token:=parts[1]
		expectedKey:=os.Getenv("CONDUCTOR_API_KEY")
        if token != expectedKey {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid api key"})
            c.Abort()
            return
        }
	    c.Next()

	}
}