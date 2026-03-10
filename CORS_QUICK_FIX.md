# 🚀 CORS Error - QUICK FIX

## The Error You're Seeing:
```
Access to XMLHttpRequest at 'http://localhost:8080/api/v1/auth/login' from origin 'http://localhost:5173' 
has been blocked by CORS policy
```

---

## ✅ SOLUTION (2 Steps):

### Step 1: I've Already Updated `.env`

Your `.env` file now has:
```env
ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

### Step 2: **RESTART YOUR SERVER** ⚠️

**This is the most important step!**

```bash
# Stop the current server (press Ctrl+C in the terminal where it's running)

# Then restart it:
go run main.go
```

---

## 🧪 Test It Works:

### Option 1: Test from your frontend
Just try logging in again from your React app. The CORS error should be gone!

### Option 2: Run the test script
```bash
chmod +x mocks/test-cors.sh
./mocks/test-cors.sh
```

### Option 3: Manual curl test
```bash
curl -X OPTIONS http://localhost:8080/api/v1/auth/login \
  -H "Origin: http://localhost:5173" \
  -H "Access-Control-Request-Method: POST" \
  -v
```

Look for this in the response:
```
< Access-Control-Allow-Origin: http://localhost:5173
```

---

## ✅ What I Fixed:

1. ✅ Added `ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000` to `.env`
2. ✅ Created `.env.example` with CORS configuration
3. ✅ Created `docs/CORS_FIX.md` - detailed guide
4. ✅ Created `mocks/test-cors.sh` - automated CORS testing script

**Your CORS middleware was already in place!** You just needed the configuration.

---

## 🐛 If It Still Doesn't Work:

1. **Did you restart the server?** (Most common issue!)
2. **Is the server running on port 8080?**
   ```bash
   curl http://localhost:8080/health
   ```
3. **Check the .env file:**
   ```bash
   cat .env | grep ALLOWED_ORIGINS
   ```
4. **Is your frontend on port 5173?** If not, update `.env` with the correct port

---

## 📝 For Production:

When deploying to production, update `.env`:
```env
ALLOWED_ORIGINS=https://yourdomain.com
```

**Never use `*` in production!**

---

## 🎯 Next Steps After CORS is Fixed:

1. Create a user (signup)
2. Login with that user
3. Verify password hash: `go run cmd/check-users/main.go`

---

**Just restart the server and try again!** 🚀

